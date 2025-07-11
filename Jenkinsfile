#!groovy

def artUploadServer = Artifactory.server('artifactory')

pipeline {

    agent {
        label 'dind'
    }

    options {
        buildDiscarder(logRotator(artifactDaysToKeepStr: '1', artifactNumToKeepStr: '1', daysToKeepStr: '5', numToKeepStr: '10'))
    }

    environment {
        ARCH = 'amd64'
        APP_NAME = 'cspapplication'
        DTR = 'artifactory.apps.gevernova.net'
        DTR_CREDS = credentials('CSP_DTR_CREDENTIALS')

        //Release Notes
        JIRA_PROJECT = ""
        JIRA_URL = "https://stamp.gs.ec.ge.com/jira"
        CONFLUENCE_URL = "https://stamp.gs.ec.ge.com/confluence"
        CONFLUENCE_PAGE = ""
        CONFLUENCE_SPACE = ""
        RN_APP_NAME = "application"
    }

    stages {

        stage('Build and Test') {
            steps {
                echo "Building..."
                sh 'docker login $DTR -u $DTR_CREDS_USR -p $DTR_CREDS_PSW'
                sh 'ARCH=amd64 scripts/buildapplication'
                sh 'ARCH=amd64 scripts/buildcontainer'
                sh 'ARCH=arm64 scripts/buildapplication'
                sh 'ARCH=arm64 scripts/buildcontainer'
                sh 'ARCH=arm scripts/buildapplication'
                sh 'ARCH=arm scripts/buildcontainer'
            }
            post {
                success {
                    echo "OK"
                }
                failure {
                    echo "KO"
                }
            }
        }

        stage('Code Coverage') {
            steps {
                echo "Code Coverage Scan..."
                sh 'scripts/testapplication'
                cobertura coberturaReportFile: "coverage.xml"
            }
            post {
                success {
                    echo "OK"
                }
                failure {
                    echo "KO"
                }
            }
        }

        stage('Functional tests') {
            when {
                beforeAgent true
                not {
                    anyOf {
                        changeRequest()
                        branch 'master'
                        branch 'release/*'
                    }
                }
            }
            steps {
                script {
                    try {
                        echo "Running functional tests..."
                        readVersion('.')
                        def statusCode = sh( script:"cp -r proto ./tests/functional_tests/ && cd ./tests/functional_tests && ./runTests.sh $APP_VERSION", returnStatus:true )
                        if(statusCode != 0) {
                            error 'KO'
                        }else {
                            readVersion('.')
                            withCredentials([
                            usernamePassword(credentialsId: 'CSP_ARTIFACTORY_CREDS_TOKEN', passwordVariable: 'PASSWORD', usernameVariable: 'USER'),
                            string(credentialsId: 'JIRA_TOKEN', variable: 'JIRA_TOKEN')
                            ]) {
                                sh 'cd ./tests/functional_tests && docker build -t xray-connector --build-arg HTTP_PROXY=$https_proxy --build-arg NO_PROXY=$NO_PROXY --build-arg SSO_USER=$USER --build-arg SSO_PASSWORD=$PASSWORD --build-arg BUILD_VERSION=$APP_VERSION --build-arg JIRA_URL=$JIRA_URL --build-arg JIRA_TOKEN=$JIRA_TOKEN ./apps/xray-connector/ '
                                sh 'cd ./tests/functional_tests && docker run --name xray-connector --volume ./reports/:/cucumber/reports/ xray-connector'
                            }
                        }
                    }
                    catch(Exception e) {
                        echo "Functional tests failed but continuing pipeline: ${e.getMessage()}"
                    }
                }
            }
            post {
                always {
                    script {
                        sh '''
                        docker logs xray-connector
                        docker rm xray-connector
                        docker rmi xray-connector
                        '''
                    }
                }
                success {
                    echo "OK"
                }
                failure {
                    echo "KO"
                }
            }
        }

        stage('OSS Scan') {
            steps {
                withCredentials([usernamePassword(credentialsId: 'CSP_ARTIFACTORY_CREDS_TOKEN', passwordVariable: 'PASSWORD', usernameVariable: 'USER')]) {
                    echo "OSS Scan..."
                    sh 'scripts/ossscan $USER $PASSWORD'
                }
            }
            post {
                success {
                    echo "OK"
                }
                failure {
                    echo "KO"
                }
            }
        }

        stage('Generate release notes') {
            agent {
                docker {
                    image 'artifactory.apps.gevernova.net/artifactory/devops-docker/auto-rn-docker-image'
                    label 'dind'
                }
            }
            when {
                beforeAgent true
                buildingTag()
            }
            steps {
                script {
                    withCredentials([
                        usernamePassword(credentialsId: 'CSP_ARTIFACTORY_CREDS_TOKEN', passwordVariable: 'PASSWORD', usernameVariable: 'USER'),
                        string(credentialsId: 'JIRA_TOKEN', variable: 'JIRA_TOKEN'),
                        string(credentialsId: 'CONFLUENCE_TOKEN', variable: 'CONFLUENCE_TOKEN')
                        ]) {
                        try {
                            readVersion('.')
                            sh '''
                                pip config set global.extra-index-url https://\${USER}:\${PASSWORD}@artifactory.apps.gevernova.net/artifactory/api/pypi/devops-tools/simple
                                pip install automatic-release-notes==1.18.0
                                pip install natsort==8.4.0
                                auto-rn generate --project $JIRA_PROJECT --version $RN_APP_NAME-v$APP_VERSION --status \"In Progress,Internal Review,Implemented,Ready For Testing,In Test,In Review,Done\" --disable-verifications
                                auto-rn upload --file RN-$RN_APP_NAME-v$APP_VERSION.pdf --confluence-space $CONFLUENCE_SPACE --page-name="$CONFLUENCE_PAGE"
                                '''
                        } catch(err)  {
                            echo "Error cause: ${err}"
                            error 'Problem Generating Release Note'
                        }
                    }
                }
            }
        }

        stage('publish') {
            when {
                not {
                    branch 'master'
                }
            }
            steps {
                echo "Publishing..."
                sh 'ARCH=amd64 scripts/packageapplication'
                sh 'ARCH=arm64 scripts/packageapplication'
                sh 'ARCH=arm scripts/packageapplication'
                script {
                  def snapshot = 'YSFPW-SNAPSHOT'
                  def fileSpec = """{
                      "files": [
                        {
                          "pattern": "${APP_NAME}-*.tar.gz",
                          "target": "${snapshot}/${RN_APP_NAME}/${BRANCH_NAME}/"
                        }
                      ]
                  }"""
                  def buildInfo = artUploadServer.upload(fileSpec)
                  artUploadServer.publishBuildInfo(buildInfo)
                }
            }
            post {
                success {
                    echo "OK"
                }
                failure {
                    echo "KO"
                }
            }
        }

        stage('Deploy') {
            when {
                branch 'master' // only deploy on certain branches
            }
            steps {
                echo "Deploying..."
                sh 'ARCH=amd64 scripts/packageapplication'
                sh 'ARCH=arm64 scripts/packageapplication'
                sh 'ARCH=arm scripts/packageapplication'
                script {
                  def snapshot = 'YSFPW'
                  def fileSpec = """{
                      "files": [
                        {
                          "pattern": "${APP_NAME}-*.tar.gz",
                          "target": "${snapshot}/${RN_APP_NAME}/"
                        }
                      ]
                  }"""
                  def buildInfo = artUploadServer.upload(fileSpec)
                  artUploadServer.publishBuildInfo(buildInfo)
                }
                sh 'docker login $DTR -u $DTR_CREDS_USR -p $DTR_CREDS_PSW'
                sh 'ARCH=amd64 scripts/pushcontainer'
                sh 'ARCH=arm64 scripts/pushcontainer'
                sh 'ARCH=arm scripts/pushcontainer'
                sh 'docker logout'
            }

            post {
                success {
                    echo "OK"
                }
                failure {
                    echo "KO"
                    notifyByEmail()
                }
            }
        }

        stage('Aqua scanner') {
            agent {
                docker {
                    image 'aquasec/aqua-scanner'
                    label 'dind'
                }
            }
            when {
                beforeAgent true
                anyOf {
                    buildingTag()
                    branch 'feature/*'
                    branch 'release/*'
                    branch 'master'
                }
            }
            steps {
                echo "Aqua scanner on ${BRANCH_NAME}"
                script {
                    readVersion('.')
                    sh 'echo 10.229.23.137 api.cloudsploit.com >> /etc/hosts'
                    sh 'echo 10.229.23.151 api.cloudsploit.com >> /etc/hosts'
                    sh 'echo 10.229.23.137 api.supply-chain.cloud.aquasec.com >> /etc/hosts'
                    sh 'echo 10.229.23.151 api.supply-chain.cloud.aquasec.com >> /etc/hosts'
                    withCredentials([
                    string(credentialsId: 'AQUA_KEY', variable: 'AQUA_KEY'),
                    string(credentialsId: 'AQUA_SECRET', variable: 'AQUA_SECRET'),
                    ]){
                        try {
                            echo "Executing Aqua Scanner..."
                            sh '''
                                export TRIVY_RUN_AS_PLUGIN=aqua
                                trivy fs --scanners misconfig,vuln,secret,license --format cyclonedx --output SBOM_'''+ env.APP_VERSION + '''_CycloneDX.json --sast --reachability --skip-files '**/Dockerfile*,*_test.go' --skip-dirs 'whitesource,csp-app-signing-tools,tests' .
                            '''
                            if (env.BRANCH_NAME.contains('master')) {
                                script {
                                    def snapshot = 'YSFPW'
                                    def fileSpec = """{
                                        "files": [
                                            {
                                            "pattern": "${snapshot}/${RN_APP_NAME}/${APP_NAME}-${env.APP_VERSION}*.tar.gz",
                                            "target": "./"
                                            }
                                        ]
                                    }"""
                                    artUploadServer.download(fileSpec)
                                }
                                sh '''
                                    tar -xvzf $(pwd)/${RN_APP_NAME}/${APP_NAME}-'''+ env.APP_VERSION +'''-amd64.tar.gz
                                    tar -xvzf $(pwd)/${RN_APP_NAME}/${APP_NAME}-'''+ env.APP_VERSION +'''-arm64.tar.gz
                                    tar -xvzf $(pwd)/${RN_APP_NAME}/${APP_NAME}-'''+ env.APP_VERSION +'''-arm.tar.gz
                                    export TRIVY_RUN_AS_PLUGIN=aqua
                                    sudo trivy image --format cyclonedx --output SBOM_'''+ env.APP_VERSION +'''_CycloneDX_amd64.json --input ${APP_NAME}-'''+ env.APP_VERSION + '''-amd64.tar
                                    sudo trivy image --format cyclonedx --output SBOM_'''+ env.APP_VERSION +'''_CycloneDX_arm64.json --input ${APP_NAME}-'''+ env.APP_VERSION + '''-arm64.tar
                                    sudo trivy image --format cyclonedx --output SBOM_'''+ env.APP_VERSION +'''_CycloneDX_arm.json --input ${APP_NAME}-'''+ env.APP_VERSION + '''-arm.tar
                                '''
                                script {
                                    def snapshot = 'YSFPW'
                                    def fileSpec = """{
                                        "files": [
                                            {
                                            "pattern": "SBOM_${env.APP_VERSION}_CycloneDX*.json",
                                            "target": "${snapshot}/${RN_APP_NAME}/${env.APP_VERSION_FIRST_DIGIT}/${env.APP_VERSION}/SBOM/"
                                            }
                                        ]
                                    }"""
                                    def buildInfo = artUploadServer.upload(fileSpec)
                                    artUploadServer.publishBuildInfo(buildInfo)
                                }
                            } else {
                                script {
                                    def snapshot = 'YSFPW-SNAPSHOT'
                                    def fileSpec = """{
                                        "files": [
                                            {
                                            "pattern": "${snapshot}/${RN_APP_NAME}/${BRANCH_NAME}/${APP_NAME}-${env.APP_VERSION}*.tar.gz",
                                            "target": "./"
                                            }
                                        ]
                                    }"""
                                    artUploadServer.download(fileSpec)
                                }
                                sh '''
                                    tar -xvzf $(pwd)/${RN_APP_NAME}/'''+ env.BRANCH_NAME +'''/${APP_NAME}-'''+ env.APP_VERSION +'''-amd64.tar.gz
                                    tar -xvzf $(pwd)/${RN_APP_NAME}/'''+ env.BRANCH_NAME +'''/${APP_NAME}-'''+ env.APP_VERSION +'''-arm64.tar.gz
                                    tar -xvzf $(pwd)/${RN_APP_NAME}/'''+ env.BRANCH_NAME +'''/${APP_NAME}-'''+ env.APP_VERSION +'''-arm.tar.gz
                                    export TRIVY_RUN_AS_PLUGIN=aqua
                                    sudo trivy image --format cyclonedx --output SBOM_'''+ env.APP_VERSION +'''_CycloneDX_amd64.json --input ${APP_NAME}-'''+ env.APP_VERSION + '''-amd64.tar
                                    sudo trivy image --format cyclonedx --output SBOM_'''+ env.APP_VERSION +'''_CycloneDX_arm64.json --input ${APP_NAME}-'''+ env.APP_VERSION + '''-arm64.tar
                                    sudo trivy image --format cyclonedx --output SBOM_'''+ env.APP_VERSION +'''_CycloneDX_arm.json --input ${APP_NAME}-'''+ env.APP_VERSION + '''-arm.tar
                                '''
                                script {
                                    def snapshot = 'YSFPW-SNAPSHOT'
                                    def fileSpec = """{
                                        "files": [
                                            {
                                            "pattern": "SBOM_${env.APP_VERSION}_CycloneDX*.json",
                                            "target": "${snapshot}/${RN_APP_NAME}/${env.APP_VERSION_FIRST_DIGIT}/${env.APP_VERSION}/SBOM/"
                                            }
                                        ]
                                    }"""
                                    def buildInfo = artUploadServer.upload(fileSpec)
                                    artUploadServer.publishBuildInfo(buildInfo)
                                }
                            }
                            publishAquaResultsToHTML()
                        }
                        catch(Exception e) {
                            echo "Aqua scan failed but continuing pipeline: ${e.getMessage()}"
                        }
                    }
                }
            }
            post {
                success {
                    echo "OK"
                }
                failure {
                    echo "KO"
                }
            }
        }
    }
}

/**
 * Send notification by email when build is failing
 */
def notifyByEmail()
{
    echo "Sending email"
    echo "${JENKINS_HOME}"
    mailSubject = "Build Status for application: FAILURE"
    emailext attachLog: true,
            notifyEveryUnstableBuild: true,
            body: '${JELLY_SCRIPT,template="html"}',
            mimeType: 'text/html',
            replyTo: "donotreply@ge.com",
            subject: "Build Status for application: FAILURE",
            from: "server-jenkins@ge.com",
            to: "george.zhao1@ge.com"
}

def publishAquaResultsToHTML() {
    script {
        echo "Format Aqua report"
        publishHTML(target: [
          allowMissing: true,
          alwaysLinkToLastBuild: false,
          keepAll: true,
          reportDir: "${WORKSPACE}",
          reportFiles: "report.html",
          reportName: "Trivy Report",
        ])
    }
}

def readVersion(dir) {
    try {
        def version = readFile dir+"/version"
        env.APP_VERSION = version.split('=')[1].trim()
        env.APP_VERSION_FIRST_DIGIT = version.split('=')[1].trim().tokenize('.')[0]
        sh "echo env.APP_VERSION is ${env.APP_VERSION}"
        sh "echo env.APP_VERSION_FIRST_DIGIT is ${env.APP_VERSION_FIRST_DIGIT}"
    }
    catch(err){
        echo "Problem during version reading"
        version = '0.0.0-no_version'
        return [version, "0"]
    }
}
