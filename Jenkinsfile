pipeline {
  agent {
    kubernetes {
      cloud 'kubernetes'\
      nodeSelector 'purpose=runner'
      serviceAccount 'jenkins-agent-sa'
      yaml '''spec:
    tolerations:
    - key: "purpose"
      operator: "Equal"
      value: "runner"
      effect: "NoSchedule"
    volumes:
    - name: kaniko-secret
      secret:
        secretName: gcr-json-key
    containers:
    - name: kaniko
      image: gcr.io/kaniko-project/executor:debug
      command:
      - cat
      tty: true
      volumeMounts:
      - name: kaniko-secret
        mountPath: /kaniko/.docker
        readOnly: true
    - name: jenkins-standard-agent
      image: asia-southeast2-docker.pkg.dev/medinesia-dev/devops/jenkins-agent:latest
      imagePullPolicy: Always
      command:
      - cat
      tty: true
      resources:
        requests:
          cpu: 100m
          memory: 512Mi
        limits:
          cpu: 300m
          memory: 1Gi'''
    }
  }
  options {
    gitLabConnection('gitlab-connection-ihc')
    gitlabBuilds(builds: ['prerun', 'build', 'test', 'push', 'deploy'])
  }

  // Update the values
  environment {
    DOCKER_REGISTRY = 'asia-southeast2-docker.pkg.dev/medinesia-dev/devops'
    IMAGE_NAME = 'sample'
    SHORT_COMMIT_HASH = sh(script: 'git rev-parse --short HEAD', returnStdout: true).trim()
  }
  // End of update the values

  stages {
    stage('prerun') {
      steps {
        container('jenkins-standard-agent') {
          updateGitlabCommitStatus name: 'prerun', state: 'running'
          script {
            try {
              // Custom command here: 
              sh 'gcloud auth list'
              sh 'pwd'
              sh 'ls'
              // End of custom command
              updateGitlabCommitStatus name: 'prerun', state: 'success'
            } catch (Exception e){
              updateGitlabCommitStatus name: 'prerun', state: 'failed'
              throw e
            }
          }
        }
      }
    }
    stage('build') {
      steps {
        container('jenkins-standard-agent') {
          updateGitlabCommitStatus name: 'build', state: 'running'
          script {
            try {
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
              // def dockerTag = "${DOCKER_REGISTRY}/${IMAGE_NAME}:${version}"
              // def dockerTagLatest = "${DOCKER_REGISTRY}/${IMAGE_NAME}:latest"
              // sh "docker build -t ${dockerTag} ${dockerTagLatest} ."
              sh 'echo "Building..."; sleep 15; echo "Build finished!"'
              // End of custom command
              updateGitlabCommitStatus name: 'build', state: 'success'
            } catch (Exception e){
              updateGitlabCommitStatus name: 'build', state: 'failed'
              throw e
            }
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
    }
    stage('push') {
      steps {
        container('kaniko') {
          updateGitlabCommitStatus name: 'push', state: 'running'
          script {
            try {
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
              sh 'pwd'
              sh 'echo ${dockerTag}'
              sh '''
              /kaniko/executor --dockerfile `pwd`/Dockerfile \
                               --context `pwd` \
                               --destination ${dockerTag}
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
    }
    stage('deploy') {
      when {
          not {
              branch 'release/*' // Exclude branches starting with 'release/'
          }
          allOf {
              branch 'main'
              branch 'development'
          }
      }
      steps {
        container('jenkins-standard-agent') {
          updateGitlabCommitStatus name: 'deploy', state: 'running'
          script {
            try {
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
    }
  }
}