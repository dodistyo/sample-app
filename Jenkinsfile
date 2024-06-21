pipeline {
  agent {
    kubernetes {
      cloud 'kubernetes'
      inheritFrom 'jenkins-standard-agent'
      nodeSelector 'cloud.google.com/gke-nodepool=runner'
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
      command:
      - cat
      tty: true
      resources:
        requests:
          cpu: 100m
          memory: 256Mi
        limits:
          cpu: 300m
          memory: 512Mi'''
    }
  }
  options {
    gitLabConnection('gitlab-connection-ihc')
    gitlabBuilds(builds: ['prerun', 'build', 'test', 'push', 'deploy'])
  }
  post {
    failure {
      updateGitlabCommitStatus name: 'build', state: 'failed'
    }
    success {
      updateGitlabCommitStatus name: 'build', state: 'success'
    }
    aborted {
      updateGitlabCommitStatus name: 'build', state: 'canceled'
    }
  }

  stages {
    stage('prerun') {
      steps {
        container('jenkins-standard-agent') {
          updateGitlabCommitStatus name: 'prerun', state: 'running'
          script {
            try {
              sh 'gcloud auth list'
              sh 'pwd'
              sh 'ls'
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
              sh 'echo "Building..."; sleep 10; echo "Build finished!"'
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
              sh 'echo "Testing..."; sleep 3; echo "Test finished!"'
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
        container('jenkins-standard-agent') {
          updateGitlabCommitStatus name: 'push', state: 'running'
          script {
            try {
              sh 'echo "Pushing..."; sleep 5; echo "Push finished!"'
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
      steps {
        container('jenkins-standard-agent') {
          updateGitlabCommitStatus name: 'deploy', state: 'running'
          script {
            try {
              sh 'echo "Deploying..."; sleep 5; echo "Deploy finished!"'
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