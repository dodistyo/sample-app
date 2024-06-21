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
    gitlabBuilds(builds: ['prerun'])
  }

  stages {
    stage('Prerun') {
      steps {
        container('jenkins-standard-agent') {
          sh 'gcloud auth list'
          sh 'pwd'
          sh 'ls'
        }
      }
    }
    stage('Update GitLab'){
      steps {
        echo 'Notify GitLab'
        updateGitlabCommitStatus name: 'build', state: 'pending'
        updateGitlabCommitStatus name: 'build', state: 'success'
      }
    }
  }
}