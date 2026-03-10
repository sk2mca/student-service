package middlewares

import (
	"fmt"

	"bms.com/pkg/config"
	vault "github.com/hashicorp/vault/api"
)

type DBSecret struct {
	Host     string
	Port     string
	DbName   string
	Username string
	Password string
}

type MinIOSecret struct {
	Host     string
	PORT     string
	Username string
	Password string
}

type Secrets struct {
	DBSecret    *DBSecret
	MinIOSecret *MinIOSecret
}

func FetchSecretsFromVault(cfg *config.Config) (secrets *Secrets, err error) {

	config := vault.DefaultConfig()
	config.Address = cfg.VAULT_URL

	client, err := vault.NewClient(config)
	if err != nil {
		return nil, err
	}

	client.SetToken(cfg.VAULT_TOKEN)

	secret, err := client.Logical().Read(cfg.POSTGRES_SECRET_PATH)
	if err != nil {
		return nil, err
	} else {
		fmt.Println("Secret Read Succfully")
	}

	data := secret.Data["data"].(map[string]interface{})

	dbSecret := &DBSecret{
		Host:     data["db_host"].(string),
		Port:     data["db_port"].(string),
		DbName:   data["db_name"].(string),
		Username: data["db_username"].(string),
		Password: data["db_password"].(string),
	}

	secret, err = client.Logical().Read(cfg.MINIO_SECRET_PATH)
	if err != nil {
		return nil, err
	}

	data = secret.Data["data"].(map[string]interface{})

	//data["minio_host"].(string)
	minioSecret := &MinIOSecret{
		Host:     data["minio_host"].(string),
		PORT:     data["minio_port"].(string),
		Username: data["minio_username"].(string),
		Password: data["minio_password"].(string),
	}

	return &Secrets{DBSecret: dbSecret, MinIOSecret: minioSecret}, err
}

/*
func LoadSecrets() (map[string]interface{}, error) {

	config := vault.DefaultConfig()
	config.Address = os.Getenv("VAULT_ADDR")

	client, err := vault.NewClient(config)
	if err != nil {
		return nil, err
	}

	// Read k8s ServiceAccount JWT
	jwt, err := os.ReadFile("/var/run/secrets/kubernetes.io/serviceaccount/token")
	if err != nil {
		return nil, err
	}

	loginData := map[string]interface{}{
		"role": "student-role",
		"jwt":  string(jwt),
	}

	resp, err := client.Logical().Write("auth/kubernetes/login", loginData)
	if err != nil {
		return nil, err
	}

	client.SetToken(resp.Auth.ClientToken)

	// IMPORTANT → KV v2 requires /data/
	secret, err := client.Logical().Read("secret/data/student-service")
	if err != nil {
		return nil, err
	}

	if secret == nil || secret.Data == nil {
		return nil, fmt.Errorf("no secret found")
	}

	return secret.Data["data"].(map[string]interface{}), nil
}
*/
