
pipeline {
    agent any

    parameters {
        choice(
            name: 'OS',
            choices: ['all', 'linux', 'darwin', 'windows'],
            description: 'Target operating system'
        )

        choice(
            name: 'ARCH',
            choices: ['all', 'amd64', 'arm64'],
            description: 'Target architecture'
        )

        string(
            name: 'APP_VERSION',
            defaultValue: '1.0.0',
            description: 'Application version'
        )

        booleanParam(
            name: 'SKIP_TESTS',
            defaultValue: false,
            description: 'Skip running tests'
        )
    }

    environment {
        APP_NAME = 'app'
    }

    options {
        timestamps()
        buildDiscarder(logRotator(numToKeepStr: '10'))
        timeout(time: 30, unit: 'MINUTES')
    }

    stages {
        stage('Checkout') {
            steps {
                checkout scm
            }
        }

        stage('Environment') {
            steps {
                sh 'go version'
                sh 'go env GOOS GOARCH'
            }
        }

        stage('Tests') {
            when {
                expression {
                    return !params.SKIP_TESTS
                }
            }
            steps {
                sh 'go test -v ./...'
            }
        }

        stage('Build') {
            steps {
                script {
                    def operatingSystems = params.OS == 'all'
                        ? ['linux', 'darwin', 'windows']
                        : [params.OS]

                    def architectures = params.ARCH == 'all'
                        ? ['amd64', 'arm64']
                        : [params.ARCH]

                    sh 'mkdir -p build'

                    for (os in operatingSystems) {
                        for (arch in architectures) {
                            def extension = os == 'windows' ? '.exe' : ''

                            def output = "build/${APP_NAME}_${os}_${arch}${extension}"

                            echo "Building ${os}/${arch}"

                            sh """
                                CGO_ENABLED=0 \
                                GOOS=${os} \
                                GOARCH=${arch} \
                                go build \
                                -ldflags="-X main.version=${params.APP_VERSION}" \
                                -o ${output} .
                            """
                        }
                    }
                }
            }
        }

        stage('Archive Artifacts') {
            steps {
                archiveArtifacts(
                    artifacts: 'build/*',
                    fingerprint: true
                )
            }
        }
    }

    post {
        success {
            echo 'Build completed successfully!'
        }

        failure {
            echo 'Build failed!'
        }

        always {
            echo 'Pipeline execution finished.'
        }
    }
}
