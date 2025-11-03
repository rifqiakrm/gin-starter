## Deployment

This project uses **GitLab CI/CD** to handle linting, building Docker images, and deploying to Kubernetes on Google Cloud Platform (GCP).

### Pipeline Overview

The pipeline consists of the following stages:

1. **Lint** – Run code quality checks.
2. **Build** – Build and push the Docker image to the registry.
3. **Deploy (Develop)** – Deploy the latest image to the Kubernetes cluster.
4. **Clean-up Cache** – Optional manual stage to clean up Docker cache.

---

### Lint Stage

* Runs on branches: `merge_request`.
* Uses custom image: `rifqiakrm/go-base:latest`.
* Executes:

  ```bash
  make pretty
  ```
* Ensures code is formatted, linted, and tidy before continuing.

---

### Build Stage

* Runs only on `main` and `dev` branches.
* Builds the Docker image using BuildKit and pushes it to the registry.
* Registry image format:

  ```
  gin-starter:$CI_COMMIT_BRANCH-$CI_COMMIT_SHORT_SHA
  ```
* Example script:

  ```bash
  DOCKER_BUILDKIT=1 docker build -t $CI_REGISTRY_IMAGE .
  echo "$DOCKER_PASSWORD" | docker login -u "$DOCKER_USER" --password-stdin
  docker push $CI_REGISTRY_IMAGE
  ```

---

### Deploy to Develop

* Runs only on `main` and `dev` branches.
* Uses `google/cloud-sdk:latest` image.
* Depends on the **Build** stage.
* Deployment steps:

    1. Copy credentials and `.env` file into the job.
    2. Authenticate with GCP using service account key.
    3. Connect to GKE cluster `dev-internal` in region `asia-southeast2-c`.
    4. Recreate Kubernetes secret from `.env` file:

       ```bash
       kubectl delete secret gin-starter-v2-secret -n learnxpert-corporate || true
       kubectl create secret generic gin-starter-v2-secret --from-env-file=.env -n learnxpert-corporate
       ```
    5. Update deployment image:

       ```bash
       kubectl set image deployment.apps/gin-starter-v2 gin-starter-v2=$CI_REGISTRY_IMAGE --namespace=learnxpert-corporate
       ```
    6. Wait for rollout status to confirm success.

---

### Clean-up Cache

* Runs on `main`, `dev`, and `merge_request` branches.
* Manual trigger.
* Frees up disk space on runners by pruning Docker images and build cache:

  ```bash
  docker image prune -af
  docker builder prune
  ```

---

### Managing Environment Variables

* Sensitive configuration values (DB credentials, API keys, etc.) should **not** be committed to the repo.
* They are stored svc **GitLab CI/CD Variables** in the project/group settings.
* To update environment values:

    1. Go to **GitLab → Settings → CI/CD → Variables**.
    2. Update or add the variable (e.g., database URL, API key).
    3. Re-run the pipeline or trigger redeploy.
* The `.env` file referenced in the pipeline is dynamically populated from these variables during deployment.
* **Important:** If you do **not** have access to CI/CD Variables, escalate to the **Lead Engineer** or **DevOps team** to request updates.

---

### Escalation Guidelines

Some situations require escalation to the **Lead Engineer** or **DevOps team**:

* **Cluster Authentication Issues**
  If `gcloud auth` or `kubectl get-credentials` fails → escalate to DevOps.

* **Deployment Rollout Stuck**
  If `kubectl rollout status` does not succeed after retries → notify Lead/DevOps to inspect pods and logs.

* **Secret or Config Errors**
  If Kubernetes secret creation fails (e.g., malformed `.env` or missing keys) → escalate to Lead to validate environment values.

* **Registry Login/Push Failures**
  If Docker login/push fails repeatedly (wrong credentials or CI variable misconfig) → escalate to DevOps.

* **Resource Constraints**
  If pods fail due to insufficient memory/CPU → escalate to DevOps for cluster scaling.

---

### Requirements

* **Docker-in-Docker (dind)** service for building and pushing images.
* **GCP service account credentials** (`CRED_KUBERNETES_INTERNAL`) for deployment.
* **Environment file** (`ENV_FILE`) for Kubernetes secret management.
* **Runner tags:** All jobs are configured to run on `runner-dev`.

---

### Notes

* Deployment currently targets the **develop environment** in GCP GKE.
* Production deployment flow is not yet defined but can be added following a similar pattern.
* Always ensure secrets and environment files are properly managed and rotated when needed.
* For troubleshooting, check the GitLab job logs, Kubernetes pod logs, and escalate as per the guidelines above.