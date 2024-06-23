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
          memory: 256Mi
    - name: kaniko
      image: gcr.io/kaniko-project/executor:v1.23.1-debug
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
          cpu: 500m
          memory: 1Gi
    - name: krane
      image: gcr.io/go-containerregistry/krane:debug
      volumeMounts:
      - mountPath: /shared-volume
        name: shared-volume
      command:
      - cat
      tty: true
      resources:
        requests:
          cpu: 100m
          memory: 256Mi
    volumes:
    - name: shared-volume
      emptyDir:
        sizeLimit: 100Mi'''
    }
  }
  options {
    gitLabConnection('gitlab-connection-ihc')
    // gitlabBuilds(builds: ['build', 'test', 'push', 'deploy'])
  }

  // Stages status
  environment {
    DOCKER_REGISTRY = 'asia-southeast2-docker.pkg.dev/medinesia-dev/devops'
    IMAGE_NAME = 'sample'
    SHORT_COMMIT_HASH = sh(script: 'git rev-parse --short HEAD', returnStdout: true).trim()
  }
  stages {
    stage('prerun') {
      steps {
        container('jenkins-standard-agent') {
          script {
            try {
              // Setting image tag
              // Get branch name
             // Ensure BRANCH_NAME is available
              def branchName = env.BRANCH_NAME ?: 'unknown'
              
              // Initialize version number
              def versionNumber = 'unknown'
              
              // Print BRANCH_NAME for debugging
              sh 'echo "BRANCH_NAME: ${BRANCH_NAME}"'
              
              // Check if branch name starts with 'release/'
              if (branchName.startsWith('release/')) {
                  versionNumber = branchName.split('/').last()
              }
              
              // Print version number
              echo "Version Number: ${versionNumber}"
              // Custom command here: 
              sh """
                echo 'DOCKER_REGISTRY=${DOCKER_REGISTRY}' >> /shared-volume/shared.env
                echo 'IMAGE_NAME=${IMAGE_NAME}' >> /shared-volume/shared.env
                echo 'SHORT_COMMIT_HASH=${SHORT_COMMIT_HASH}' >> /shared-volume/shared.env
                echo 'VERSION_NUMBER=${versionNumber}' >> /shared-volume/shared.env
              """
              sh "gcloud auth list"
              sh "pwd"
              sh "ls"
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
          script {
            try {
            updateGitlabCommitStatus name: 'build', state: 'running'
             sh """
                source /shared-volume/shared.env && \
                /kaniko/executor --dockerfile=`pwd`/Dockerfile \
                --context=`pwd` \
                --destination=${DOCKER_REGISTRY}/${IMAGE_NAME}:${SHORT_COMMIT_HASH} \
                --tar-path=image.tar \
                --no-push
                """
              // End of custom command
            } catch (Exception e){
              updateGitlabCommitStatus name: 'build', state: 'failed'
              throw e
            }
          }
        }
      }
      post {
        success {
          updateGitlabCommitStatus name: 'build', state: 'success'
        }
        aborted {
          updateGitlabCommitStatus name: 'build', state: 'canceled'
        }
      }
    }
    stage('test') {
      steps {
        container('jenkins-standard-agent') {
          script {
            try {
              updateGitlabCommitStatus name: 'test', state: 'running'
              // Custom command here: 
              sh 'echo "Test finished!"'
              // End of custom command
            } catch (Exception e){
              updateGitlabCommitStatus name: 'test', state: 'failed'
              throw e
            }
          }
        }
      }
      post {
        success {
          updateGitlabCommitStatus name: 'test', state: 'success'
        }
        aborted {
          updateGitlabCommitStatus name: 'test', state: 'canceled'
        }
      }
    }
    stage('push') {
      steps {
        container('krane') {
          script {
            try {
              updateGitlabCommitStatus name: 'push', state: 'running'
              // Custom command here: 
                // Build Docker image and tag it
              if (env.BRANCH_NAME == 'main'){
                sh """
                  source /shared-volume/shared.env && \
                  krane push image.tar ${DOCKER_REGISTRY}/${IMAGE_NAME}:${SHORT_COMMIT_HASH}
                  krane push image.tar ${DOCKER_REGISTRY}/${IMAGE_NAME}:latest
                """
              } else if (env.BRANCH_NAME.startsWith('release/')){
                sh """
                  source /shared-volume/shared.env && \
                  krane push image.tar ${DOCKER_REGISTRY}/${IMAGE_NAME}:${VERSION_NUMBER}
                  """
              } else {
                sh """
                  source /shared-volume/shared.env && \
                  krane push image.tar ${DOCKER_REGISTRY}/${IMAGE_NAME}:${SHORT_COMMIT_HASH}
                """
              }
              sh 'echo "Push finished!"'
              // End of custom command
            } catch (Exception e){
              updateGitlabCommitStatus name: 'push', state: 'failed'
              throw e
            }
          }
        }
      }
      post {
        success {
          updateGitlabCommitStatus name: 'push', state: 'success'
        }
        aborted {
          updateGitlabCommitStatus name: 'push', state: 'canceled'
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
          script {
            try {
              updateGitlabCommitStatus name: 'deploy', state: 'running'
              // Custom command here:
              if (env.BRANCH_NAME == 'main'){
                sh 'echo "Deploying..."; sleep 5; echo "Deploy finished!"'
              } else if (env.BRANCH_NAME == 'development'){
                sh """
                  source /shared-volume/shared.env && \
                  gcloud container clusters get-credentials medinesia-dev --zone asia-southeast2-c --project medinesia-dev && \
                  kubectl set image deployment/sample-app sample=${DOCKER_REGISTRY}/${IMAGE_NAME}:${SHORT_COMMIT_HASH} -n sample
                """
              }else{
                sh 'echo "Do something else!"'
              }
              // End of custom command
            } catch (Exception e){
              updateGitlabCommitStatus name: 'deploy', state: 'failed'
              throw e
            }
          }
        }
      }
      post {
        success {
          updateGitlabCommitStatus name: 'deploy', state: 'success'
        }
        aborted {
          updateGitlabCommitStatus name: 'deploy', state: 'canceled'
        }
      }
    }
  }
}
