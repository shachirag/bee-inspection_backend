package mongodbrealm

// import (
// 	"bytes"
// 	"encoding/json"
// 	"fmt"
// 	"net/http"
// 	"os"
// )

// func CreateMongoDbRealmUser(email, password, accessToken string) (string, error) {
// 	groupId := os.Getenv("MONGO_REALM_GROUP_ID")
// 	appId := os.Getenv("MONGO_REALM_APP_ID")

// 	url := fmt.Sprintf("https://services.cloud.mongodb.com/api/admin/v3.0/groups/%s/apps/%s/users", groupId, appId)
// 	body := map[string]string{
// 		"email":    email,
// 		"password": password,
// 	}

// 	jsonData, err := json.Marshal(body)
// 	if err != nil {
// 		return "", err
// 	}

// 	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
// 	if err != nil {
// 		return "", err
// 	}
// 	req.Header.Set("Content-Type", "application/json")
// 	req.Header.Set("Authorization", "Bearer "+accessToken)

// 	client := &http.Client{}
// 	resp, err := client.Do(req)
// 	if err != nil {
// 		return "", err
// 	}
// 	defer resp.Body.Close()

// 	if resp.StatusCode != http.StatusCreated {
// 		return "", fmt.Errorf("failed to create user: %s", resp.Status)
// 	}

// 	var result map[string]interface{}
// 	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
// 		return "", err
// 	}

// 	userId, ok := result["_id"].(string)
// 	if !ok {
// 		return "", fmt.Errorf("failed to retrieve user ID from response")
// 	}

// 	return userId, nil
// }
