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
      containers:
      - name: jenkins
        image: asia-southeast2-docker.pkg.dev/medinesia-dev/devops/jenkins-agent:latest
        resources:
          requests:
            cpu: 100m
            memory: 256Mi
          limits:
            cpu: 300m
            memory: 512mi
      '''
    }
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