# =========================
# VARIABLES
# =========================

APP_NAME=student-service
IMAGE=$(APP_NAME):1.0
CLUSTER=cluster-one

DOCKERFILE=hack/Dockerfile
HELM_DIR=hack/helm
RELEASE=$(APP_NAME)

# =========================
# LOCAL DEVELOPMENT
# =========================

run:
	go run ./cmd

tidy:
	go mod tidy

# =========================
# DOCKER
# =========================

docker-build:
	docker build -f $(DOCKERFILE) -t $(IMAGE) .

docker-remove:
	docker rmi $(IMAGE)

# =========================
# K3D
# =========================

k3d-load:
	k3d image import $(IMAGE) -c $(CLUSTER)

# =========================
# HELM
# =========================

helm-install:
	helm install $(RELEASE) $(HELM_DIR)

helm-upgrade:
	helm upgrade $(RELEASE) $(HELM_DIR)

helm-delete:
	helm uninstall $(RELEASE)

# =========================
# KUBERNETES DEBUG
# =========================

pods:
	kubectl get pods

logs:
	kubectl logs -l app=$(APP_NAME) -f

# =========================
# FULL DEPLOY PIPELINE
# =========================

deploy: docker-build k3d-load helm-upgrade

fresh: docker-build k3d-load helm-install