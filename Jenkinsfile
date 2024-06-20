pipeline {
  agent {
    kubernetes {
      yaml '''
        apiVersion: v1
        kind: Pod
        metadata: 
          labels:
            app: jenkins-agent
          name: jenkins-agent
        spec:
          nodeSelector:
            cloud.google.com/gke-nodepool: runner
          serviceAccountName: jenkins-agent-sa
          tolerations:
          - key: "purpose"
            operator: "Equal"
            value: "runner"
            effect: "NoSchedule"
          containers:
          - name: jenkins-agent
            image: asia-southeast2-docker.pkg.dev/medinesia-dev/devops/jenkins-agent:latest
            command:
              - cat
            tty: true
            resources:
              requests:
                cpu: 250m
                memory: 500Mi
              limits:
                cpu: 500m
                memory: 1Gi
        '''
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