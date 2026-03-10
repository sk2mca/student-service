package middlewares

import (
	"fmt"

	"bms.com/pkg/domain"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func (dbconf *DBSecret) ConfigreDB() (db *gorm.DB, err error) {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		dbconf.Host,
		dbconf.Port,
		dbconf.Username,
		dbconf.Password,
		dbconf.DbName,
	)
	db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})

	db.AutoMigrate(&domain.Student{})

	return db, err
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
