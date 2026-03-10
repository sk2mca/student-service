 kubectl create secret generic vault-credentials \
  --from-literal=token=<VAULT_ROOT_TOKEN>

/student-service
docker build -f hack/Dockerfile -t student-service:1.0 .


k3d image import student-service:1.0 -c cluster-one

/student-service/hack
helm upgrade student-service ./helm


