pipeline {
    agent any
    options {
        disableConcurrentBuilds()
        timeout(time: 25, unit: 'MINUTES')
    }
    stages {
        stage('Generate') {
            steps { sh 'task generate' }
        }
        stage('Unit tests') {
            steps { sh 'task unit-test' }
        }
        stage('Lint') {
            steps { sh 'task lint' }
        }
        stage('Frontend') {
            steps { sh 'task frontend:build' }
        }
        stage('Integration tests') {
            steps { sh 'task test' }
            post {
                failure {
                    sh 'docker compose -p soundscout-ci -f docker-compose.ci.yml -f docker-compose.test.yml logs --no-color'
                }
                always { sh 'task test-cleanup' }
            }
        }
    }
}
