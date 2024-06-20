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
          tolerations:
          - key: "purpose"
            operator: "Equal"
            value: "runner"
            effect: "NoSchedule"
          containers:
          - name: jenkins-agent
            image: asia-southeast2-docker.pkg.dev/medinesia-dev/devops/jenkins-agent:latest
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
          // Authenticate with Docker registry (if needed)
          sh 'gcloud auth list'
        }
      }
    }

    // stage('Build Docker Image') {
    //   steps {
    //     container('jenkins-agent') {
    //       // Authenticate with Docker registry (if needed)
    //       docker.withRegistry('', 'dockerhub-credentials-id') {
    //           // Build Docker image
    //           def dockerImage = docker.build(DOCKER_IMAGE)
    //       }
    //     }
    //   }
    // }
    
    // stage('Push to Docker Registry') {
    //     steps {
    //         container('jenkins-agent') {
    //             // Authenticate with Docker registry
    //             docker.withRegistry('', 'dockerhub-credentials-id') {
    //                 // Push Docker image to registry
    //                 dockerImage.push()
    //             }
    //         }
    //     }
    // }
    
    // stage('Deploy to Kubernetes') {
    //     steps {
    //         script {
    //             // Load kubeconfig from credentials
    //             withCredentials([file(credentialsId: 'kubeconfig-credentials-id', variable: 'KUBECONFIG')]) {
    //                 // Apply Kubernetes deployment YAML (or use kubectl commands)
    //                 sh "kubectl --kubeconfig=$KUBECONFIG apply -f deployment.yaml -n $K8S_NAMESPACE"
    //             }
    //         }
    //     }
    // }
  }
}