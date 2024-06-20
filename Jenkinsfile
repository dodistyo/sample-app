pipeline {
  agent {
    kubernetes {
      cloud 'kubernetes'
      namespace 'jenkins'
      retries 2
    }
  }
  stages {
    stage('Prerun') {
      steps {
        container('jenkins-agent') {
          sh 'gcloud auth list'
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