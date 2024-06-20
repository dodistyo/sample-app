pipeline {
  agent {
    kubernetes {
      cloud 'kubernetes'
      namespace 'jenkins'
      inheritFrom 'jenkins-standard-agent'
      retries 2
      yaml '''spec:
      nodeSelector:
        cloud.google.com/gke-nodepool: runner
      serviceAccountName: jenkins-agent-sa
      tolerations:
      - key: "purpose"
        operator: "Equal"
        value: "runner"
        effect: "NoSchedule"
      '''
    }
  }
  environment {
    GITLAB_CREDENTIALS = credentials('gitlab-access-ihc') // Use the ID of the credentials stored in Jenkins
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