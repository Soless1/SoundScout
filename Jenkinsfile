pipeline {
    agent any
    options {
        disableConcurrentBuilds()
        timeout(time: 45, unit: 'MINUTES')
    }
    stages {
        stage('Generate') {
            steps {
                sh 'task generate'
                sh '''
                    git diff --exit-code -- scout/internal/repository scout/internal/usecase
                    untracked="$(git ls-files --others --exclude-standard -- scout/internal/repository scout/internal/usecase)"
                    if [ -n "$untracked" ]; then
                        printf 'Generated files are missing from the repository:\\n%s\\n' "$untracked"
                        exit 1
                    fi
                '''
            }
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
        stage('Backend build') {
            steps { sh 'task build' }
        }
        stage('Integration tests') {
            steps { sh 'task test' }
            post {
                failure {
                    sh 'docker compose -p soundscout-ci -f docker-compose.ci.yml -f docker-compose.test.yml logs --no-color clickhouse || true'
                }
                always { sh 'task test-cleanup' }
            }
        }
        stage('Deploy') {
            steps {
                withCredentials([
                    string(
                        credentialsId: 'soundscout-jwt-secret',
                        variable: 'AUTH_JWT_SECRET'
                    ),
                    string(
                        credentialsId: 'soundscout-admin-password',
                        variable: 'AUTH_ADMIN_PASSWORD'
                    )
                ]) {
                    sh 'docker compose -p soundscout -f docker-compose.yml up --build -d --remove-orphans'
                }
            }
        }
    }
}
