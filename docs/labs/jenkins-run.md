# Запуск CI/CD SoundScout через Jenkins на Windows

Для сборки и запуска контейнеров нужен Docker Desktop с Linux containers.

## 1. Запустить Jenkins

Открой Docker Desktop и дождись статуса **Engine running**. В PowerShell из корня репозитория выполни:

```powershell
docker compose -f docker-compose.jenkins.yml up -d --build
docker compose -f docker-compose.jenkins.yml exec jenkins cat /var/jenkins_home/secrets/initialAdminPassword
```

Открой <http://localhost:8081>, введи начальный пароль, установи рекомендуемые плагины и создай администратора. Для pipeline потребуются плагины Pipeline и Git.

## 2. Создать pipeline

В Jenkins выбери **New Item → Pipeline**, задай имя `SoundScout`, затем в разделе **Pipeline** выбери **Pipeline script from SCM**:

- SCM: Git
- Repository URL: `https://github.com/Soless1/SoundScout.git`
- Branch: `*/main`
- Script Path: `Jenkinsfile`

Для приватного репозитория добавь Git credentials. Нажми **Save → Build Now**. Стадии pipeline: Generate, Unit tests, Lint, Frontend, Integration tests. На первом запуске Docker загрузит образы и соберёт сервисы; это может занять несколько минут.

## 3. Показать результат

Открой запуск в **Build History**, затем **Console Output** и **Stage View**. Для видео покажи успешные стадии и итоговый `Finished: SUCCESS`.

Остановка Jenkins (настройки сохраняются):

```powershell
docker compose -f docker-compose.jenkins.yml down
```

Удаление Jenkins вместе с настройками:

```powershell
docker compose -f docker-compose.jenkins.yml down -v
```

Обе команды требуют работающего Docker Desktop.
