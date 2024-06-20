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
  }
}