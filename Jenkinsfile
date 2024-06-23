pipeline {
  agent {
    kubernetes {
      cloud 'kubernetes'
      nodeSelector 'purpose=runner'
      serviceAccount 'jenkins-agent-sa'
      yaml '''spec:
    tolerations:
    - key: "purpose"
      operator: "Equal"
      value: "runner"
      effect: "NoSchedule"
    containers:
    - name: jenkins-standard-agent
      image: asia-southeast2-docker.pkg.dev/medinesia-dev/devops/jenkins-agent:latest
      imagePullPolicy: Always
      volumeMounts:
      - mountPath: /shared-volume
        name: shared-volume
      command:
      - cat
      tty: true
      resources:
        requests:
          cpu: 100m
          memory: 512Mi
        limits:
          cpu: 300m
          memory: 1Gi
    - name: kaniko
      image: gcr.io/kaniko-project/executor:v1.23.1-debug
      volumeMounts:
      - mountPath: /shared-volume
        name: shared-volume
      command:
      - cat
      tty: true
    - name: krane
      image: gcr.io/go-containerregistry/krane:debug
      volumeMounts:
      - mountPath: /shared-volume
        name: shared-volume
      command:
      - cat
      tty: true
    volumes:
    - name: shared-volume
      emptyDir:
        sizeLimit: 100Mi'''
    }
  }
  options {
    gitLabConnection('gitlab-connection-ihc')
    gitlabBuilds(builds: ['build', 'test', 'push', 'deploy'])
  }

  // Stages status
  environment {
    SHORT_COMMIT_HASH = sh(script: 'git rev-parse --short HEAD', returnStdout: true).trim()
    BUILD_STAGE_EXECUTED = false
    TEST_STAGE_EXECUTED = false
    PUSH_STAGE_EXECUTED = false
    DEPLOY_STAGE_EXECUTED = false
  }
  stages {
    stage('prerun') {
      steps {
        container('jenkins-standard-agent') {
          script {
            try {
              // Custom command here: 
              sh '''
                echo 'DOCKER_REGISTRY=asia-southeast2-docker.pkg.dev/medinesia-dev/devops' >> /shared-volume/shared.env
                echo 'IMAGE_NAME=sample' >> /shared-volume/shared.env
                echo 'SHORT_COMMIT_HASH=${SHORT_COMMIT_HASH}' >> /shared-volume/shared.env
              '''
              sh 'cat /shared-volume/shared.env'
              sh 'gcloud auth list'
              sh 'pwd'
              sh 'ls'
              sh "gcloud auth configure-docker asia-southeast2-docker.pkg.dev"
              // End of custom command
            } catch (Exception e){
              throw e
            }
          }
        }
      }
    }
    stage('build') {
      steps {
        container('kaniko') {
          updateGitlabCommitStatus name: 'build', state: 'running'
          script {
            try {
              // Setup shared env for containers
              def envFile = readFile '/shared-volume/shared.env'
              envFile.readLines().each { line ->
                  def (key, value) = line.tokenize('=')
                  env."${key}" = "${value}"
              }
              // Custom command here: 
              // Setting image tag
                // Extract branch name
              def version = '${SHORT_COMMIT_HASH}'
              def branchName = env.BRANCH_NAME
              if (branchName != null && branchName.startsWith('release/')){
                // Extract version after 'release/' prefix
                version = branchName =~ /^release\/(.*)$/
                if (version.size() > 0) {
                    version = version[0][1]
                } else {
                    version = 'unknown'
                }
              }
              // End of setting image tag
                // Build Docker image and tag it
              def dockerTag = "${DOCKER_REGISTRY}/${IMAGE_NAME}:${version}"
             sh """
                /kaniko/executor --dockerfile=`pwd`/Dockerfile \
                --context=`pwd` \
                --destination=${dockerTag} \
                --tar-path=image.tar \
                --no-push
                """
              // End of custom command
              updateGitlabCommitStatus name: 'build', state: 'success'
            } catch (Exception e){
              updateGitlabCommitStatus name: 'build', state: 'failed'
              throw e
            }
          }
        }
      }
      post {
        success {
          script{
            env.BUILD_STAGE_EXECUTED = true
          }
        }
      }
    }
    stage('test') {
      steps {
        container('jenkins-standard-agent') {
          updateGitlabCommitStatus name: 'test', state: 'running'
          script {
            try {
              // Setup shared env for containers
              def envFile = readFile '/shared-volume/shared.env'
              envFile.readLines().each { line ->
                  def (key, value) = line.tokenize('=')
                  env."${key}" = "${value}"
              }
              // Custom command here: 
              sh 'echo "Testing..."; sleep 5; echo "Test finished!"'
              // End of custom command
              updateGitlabCommitStatus name: 'test', state: 'success'
            } catch (Exception e){
              updateGitlabCommitStatus name: 'test', state: 'failed'
              throw e
            }
          }
        }
      }
      post {
        success {
          script{
            env.TEST_STAGE_EXECUTED = true
          }
        }
      }
    }
    stage('push') {
      steps {
        container('krane') {
          updateGitlabCommitStatus name: 'push', state: 'running'
          script {
            try {
              // Setup shared env for containers
              def envFile = readFile '/shared-volume/shared.env'
              envFile.readLines().each { line ->
                  def (key, value) = line.tokenize('=')
                  env."${key}" = "${value}"
              }
              // Custom command here: 
              // Setting image tag
                // Extract branch name
              def version = '${SHORT_COMMIT_HASH}'
              def branchName = env.BRANCH_NAME
              if (branchName != null && branchName.startsWith('release/')){
                // Extract version after 'release/' prefix
                version = branchName =~ /^release\/(.*)$/
                if (version.size() > 0) {
                    version = version[0][1]
                } else {
                    version = 'unknown'
                }
              }
              // End of setting image tag
                // Build Docker image and tag it
              def dockerTag = "${DOCKER_REGISTRY}/${IMAGE_NAME}:${version}"
              if (branchName == 'main'){
                sh 'krane tag image.tar ${dockerTag} latest'
                sh 'krane push ${DOCKER_REGISTRY}/${IMAGE_NAME}:latest'
              }
              sh '''
                krane push image.tar ${dockerTag}
              '''
              sh 'echo "Pushing..."; sleep 5; echo "Push finished!"'
              // End of custom command
              updateGitlabCommitStatus name: 'push', state: 'success'
            } catch (Exception e){
              updateGitlabCommitStatus name: 'push', state: 'failed'
              throw e
            }
          }
        }
      }
      post {
        success {
          script{
            env.PUSH_STAGE_EXECUTED = true
          }
        }
      }
    }
    stage('deploy') {
      // Conditional branch
      when {
        expression {
          env.BRANCH_NAME == 'main' || env.BRANCH_NAME == 'development'
        }
      }
      steps {
        container('jenkins-standard-agent') {
          updateGitlabCommitStatus name: 'deploy', state: 'running'
          script {
            try {
              // Setup shared env for containers
              def envFile = readFile '/shared-volume/shared.env'
              envFile.readLines().each { line ->
                  def (key, value) = line.tokenize('=')
                  env."${key}" = "${value}"
              }
              // Custom command here:
              sh 'echo "Deploying..."; sleep 5; echo "Deploy finished!"'
              // End of custom command
              updateGitlabCommitStatus name: 'deploy', state: 'success'
            } catch (Exception e){
              updateGitlabCommitStatus name: 'deploy', state: 'failed'
              throw e
            }
          }
        }
      }
      post {
        success {
          script{
            env.DEPLOY_STAGE_EXECUTED = true
          }
        }
      }
    }
    stage('postrun') {
      steps {
        container('jenkins-standard-agent') {
          script {
            try {
              // Setup shared env for containers
              def envFile = readFile '/shared-volume/shared.env'
              envFile.readLines().each { line ->
                  def (key, value) = line.tokenize('=')
                  env."${key}" = "${value}"
              }
              // Custom command here: 
              if (!env.BUILD_STAGE_EXECUTED.toBoolean()) {
                updateGitlabCommitStatus name: 'build', state: 'canceled'
              }
              if (!env.TEST_STAGE_EXECUTED.toBoolean()) {
                updateGitlabCommitStatus name: 'test', state: 'canceled'
              }
              if (!env.PUSH_STAGE_EXECUTED.toBoolean()) {
                updateGitlabCommitStatus name: 'push', state: 'canceled'
              }
              if (!env.DEPLOY_STAGE_EXECUTED.toBoolean()) {
                updateGitlabCommitStatus name: 'deploy', state: 'canceled'
              }
              // End of custom command
            } catch (Exception e){
              throw e
            }
          }
        }
      }
    }
  }
}
