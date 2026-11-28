"""Smoke test against a running demo stack. Requires Python and playwright.

Creates demo jobs; leaves them available in the UI. Screenshots go to .qa/.
Run from the repository root: python integration-tests/browser/e2e.py
"""

import json
import os
import urllib.error
import time
import urllib.request
from pathlib import Path

from playwright.sync_api import sync_playwright

BASE = 'http://127.0.0.1:5173'
OUTPUT = Path(__file__).resolve().parents[2] / '.qa'
OUTPUT.mkdir(exist_ok=True)


ACCESS_TOKEN = ''

def auth_credentials():
    values = {}
    env_file = Path(__file__).resolve().parents[2] / '.env'
    if env_file.exists():
        for line in env_file.read_text(encoding='utf-8').splitlines():
            if '=' in line and not line.startswith('#'):
                key, value = line.split('=', 1)
                values[key] = value
    login = os.getenv('AUTH_ADMIN_LOGIN', values.get('AUTH_ADMIN_LOGIN', 'admin'))
    password = os.getenv('AUTH_ADMIN_PASSWORD', values.get('AUTH_ADMIN_PASSWORD', ''))
    if not password:
        raise RuntimeError('Set AUTH_ADMIN_PASSWORD for browser checks')
    return {'login': login, 'password': password}


def api(path, body=None):
    global ACCESS_TOKEN
    if not ACCESS_TOKEN:
        request = urllib.request.Request(BASE + '/api/v1/auth/login', data=json.dumps(auth_credentials()).encode(), headers={'Content-Type': 'application/json'})
        with urllib.request.urlopen(request, timeout=15) as response:
            ACCESS_TOKEN = json.load(response)['access_token']
    data = json.dumps(body).encode() if body is not None else None
    req = urllib.request.Request(BASE + '/api/v1' + path, data=data, headers={'Content-Type': 'application/json', 'Authorization': 'Bearer ' + ACCESS_TOKEN})
    with urllib.request.urlopen(req, timeout=15) as response:
        return json.load(response)


def await_value(check, description, timeout=45):
    deadline = time.monotonic() + timeout
    while time.monotonic() < deadline:
        value = check()
        if value:
            return value
        time.sleep(.3)
    raise AssertionError('Timed out: ' + description)


def main():
    assert api('/config')['source_mode'] == 'demo', 'Run against a demo stack'
    errors = []
    with sync_playwright() as playwright:
        browser = playwright.chromium.launch(channel='msedge' if os.name == 'nt' else None, headless=True)
        page = browser.new_page(viewport={'width': 1440, 'height': 1000}, device_scale_factor=1, color_scheme='light')
        page.on('pageerror', lambda error: errors.append(str(error)))
        def screenshot(name):
            page.wait_for_function("getComputedStyle(document.querySelector('.page-content')).opacity === '1'")
            page.screenshot(path=str(OUTPUT / name), full_page=True)
        page.goto(BASE + '/create')
        page.get_by_role('heading', name='Вход', exact=True).wait_for()
        credentials = auth_credentials()
        page.get_by_label('Логин', exact=True).fill(credentials['login'])
        page.get_by_label('Пароль', exact=True).fill(credentials['password'])
        page.get_by_role('button', name='Войти', exact=True).click()
        page.get_by_role('heading', name='Создание задания', exact=True).wait_for()
        page.locator('#crawl-mode').select_option('tracks')
        page.get_by_role('heading', name='Создание задания').wait_for()
        page.get_by_text('Деморежим', exact=True).wait_for()
        for removed in ('Лабораторная', 'Новая музыка', 'Новые возможности', 'Музыка связывает', 'MUSIC DISCOVERY', 'SOUNDS WORTH', 'Поиск музыки и контактов'):
            assert removed not in page.locator('body').inner_text(), removed
        screenshot('create.png')
        page.get_by_role('button', name='Запустить поиск').click()
        page.get_by_role('alert').filter(has_text='Укажите от 1 до 10').wait_for()
        page.get_by_label('Музыкальные теги').fill('hyperpop, madk1d')
        page.get_by_label('Музыкальные теги').press('Enter')
        page.get_by_label('Максимум обрабатываемых треков').fill('80')
        with page.expect_response(lambda response: response.url.endswith('/api/v1/jobs') and response.request.method == 'POST') as response:
            page.get_by_role('button', name='Запустить поиск').click()
        job = response.value.json()
        job_id = job['id']
        page.get_by_role('heading', name='История заданий').wait_for()
        await_value(lambda: api('/jobs/' + job_id)['status'] == 'completed', 'job completion')
        finished = api('/jobs/' + job_id)
        assert finished['processed_tracks'] == 80 and finished['matched_tracks'] == 80
        row = page.locator('tbody tr').filter(has=page.get_by_text('№' + job_id, exact=True))
        row.get_by_text('Завершено', exact=True).wait_for()
        screenshot('history.png')
        row.get_by_role('link', name='Результаты').click()
        page.get_by_role('heading', name='Исполнители и треки').wait_for()
        page.get_by_role('button', name='Треки ↓').first.click()
        page.locator('.track-row').first.wait_for()
        screenshot('catalog.png')
        page.get_by_label('Контакт Telegram').select_option('true')
        page.locator('.contact-found').first.wait_for()
        page.get_by_label('Музыкальный тег').select_option('hyperpop')
        await_value(lambda: page.locator('.contact-found').count() > 0, 'filtered results')
        page.locator('.contact-found').first.click()
        page.get_by_role('heading', name='Контакты Telegram').wait_for()
        page.locator('tbody tr').first.wait_for()
        screenshot('contacts.png')
        assert all(link.get_attribute('href').startswith('https://') for link in page.locator('tbody a').all())
        await_value(lambda: (stats := api('/jobs/' + job_id + '/statistics'))['analytics']['available'] and sum(item['count'] for item in stats['analytics']['intervals']) == 80, 'Kafka → ClickHouse')
        page.goto(BASE + '/analytics?job=' + job_id)
        page.locator('.chart-column').first.wait_for()
        screenshot('analytics.png')
        stats = api('/jobs/' + job_id + '/statistics')
        assert stats['analytics']['average_request_ms'] == 120
        # One shared palette on all five screens; preserve the choice on reload.
        theme = page.get_by_role('button', name='Тёмная тема', exact=True)
        theme.click()
        assert theme.get_attribute('aria-pressed') == 'true'
        page.reload()
        assert page.locator('html').get_attribute('data-theme') == 'dark'
        assert page.evaluate("localStorage.getItem('soundscout.theme')") == 'dark'
        for route in ('create', 'history', 'catalog?job=' + job_id, 'contacts?job=' + job_id, 'analytics?job=' + job_id):
            page.goto(BASE + '/' + route)
            page.locator('h1').wait_for()
            if route.startswith('analytics'):
                page.locator('.chart-column').first.wait_for()
            elif not route.startswith('create'):
                page.locator('tbody tr').first.wait_for()
            assert page.locator('html').get_attribute('data-theme') == 'dark'
            assert page.locator('.card').first.evaluate("el => getComputedStyle(el).backgroundColor") == 'rgb(29, 34, 42)'
            screenshot('dark-' + route.split('?')[0] + '.png')
        page.get_by_role('button', name='Тёмная тема', exact=True).click()
        page.reload()
        assert page.locator('html').get_attribute('data-theme') == 'light'
        # Save without starting, then cancel from the actual history screen.
        page.goto(BASE + '/create')
        page.locator('#crawl-mode').select_option('tracks')
        page.get_by_label('Музыкальные теги').fill('ambient')
        page.get_by_label('Музыкальные теги').press('Enter')
        with page.expect_response(lambda response: response.url.endswith('/api/v1/jobs') and response.request.method == 'POST') as response:
            page.get_by_role('button', name='Сохранить задание').click()
        saved_id = response.value.json()['id']
        assert api('/jobs/' + saved_id)['status'] == 'created'
        saved_row = page.locator('tbody tr').filter(has=page.get_by_text('№' + saved_id, exact=True))
        saved_row.get_by_role('button', name='Отменить').click()
        saved_row.get_by_text('Отменено', exact=True).wait_for()
        # Cancel an active job and verify that its saved results stop changing.
        active = api('/jobs', {'tags': ['independent'], 'track_limit': 240})
        active_id = active['id']
        page.goto(BASE + '/history')
        active_row = page.locator('tbody tr').filter(has=page.get_by_text('№' + active_id, exact=True))
        active_row.get_by_role('button', name='Запустить', exact=True).click()
        await_value(lambda: api('/jobs/' + active_id)['processed_tracks'] >= 5, 'initial results')
        active_row.get_by_role('button', name='Отменить').click()
        active_row.get_by_text('Отменено', exact=True).wait_for()
        cancelled = api('/jobs/' + active_id)
        time.sleep(.5)
        assert cancelled['processed_tracks'] > 0
        assert api('/jobs/' + active_id)['processed_tracks'] == cancelled['processed_tracks']
        # Empty states and responsive pages.
        page.get_by_label('Фильтр по тегу').fill('no-such-tag')
        page.get_by_role('button', name='Найти', exact=True).click()
        page.get_by_role('heading', name='Задания не найдены').wait_for()
        page.get_by_role('button', name='Сбросить').click()
        page.locator('tbody tr').first.wait_for()
        page.set_viewport_size({'width': 390, 'height': 844})
        for route in ('create', 'analytics?job=' + job_id):
            page.goto(BASE + '/' + route)
            page.locator('h1').wait_for()
            if route.startswith('analytics'):
                page.locator('.chart-column').first.wait_for()
            assert page.evaluate('document.documentElement.scrollWidth <= innerWidth'), 'Horizontal page overflow'
            screenshot('mobile-' + route.split('?')[0] + '.png')
        page.get_by_role('button', name='Тёмная тема', exact=True).click()
        assert page.evaluate('document.documentElement.scrollWidth <= innerWidth')
        screenshot('mobile-dark-analytics.png')
        assert not errors, errors
        browser.close()
    report = {'job_id': job_id, 'processed': finished['processed_tracks'], 'artists': finished['found_artists'], 'contacts': finished['found_contacts'], 'cancelled_job_id': active_id, 'cancelled_processed': cancelled['processed_tracks'], 'analytics': stats['analytics'], 'themes': ['light', 'dark'], 'theme_persistence': True, 'browser_errors': errors}
    (OUTPUT / 'e2e.json').write_text(json.dumps(report, ensure_ascii=False, indent=2), encoding='utf-8')
    print(json.dumps(report, ensure_ascii=False, indent=2))


if __name__ == '__main__':
    main()
