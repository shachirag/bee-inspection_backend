package mongodbrealm

// import (
// 	"bytes"
// 	"context"
// 	"encoding/json"
// 	"fmt"
// 	"net/http"
// 	"os"
// 	"tbvAssistant/database"
// 	"tbvAssistant/entity"
// 	"time"

// 	"go.mongodb.org/mongo-driver/bson"
// 	"go.mongodb.org/mongo-driver/mongo"
// )

// var ctx = context.Background()

// type MongoDbRealmAccessTokenResponse struct {
// 	AccessToken  string `json:"access_token"`
// 	RefreshToken string `json:"refresh_token"`
// 	ExpiresIn    int64  `json:"expires_in,omitempty"`
// }

// type RefreshMongoDbRealmAccessTokenResponse struct {
// 	AccessToken string `json:"access_token"`
// }

// func GetOrRefreshMongoDbRealmAccessToken() (*entity.MongoDbRealmEntity, error) {
// 	tokenEntity, err := getValidMongoDbRealmTokenFromDatabase()
// 	if err != nil {
// 		if err == mongo.ErrNoDocuments {
// 			return createMongoDbRealmAccessToken(tokenEntity)
// 		}
// 		return nil, err
// 	}

// 	if tokenEntity.IsExpired() {
// 		refreshedToken, err := refreshMongoDbRealmAccessToken(tokenEntity)
// 		if err != nil {
// 			return nil, err
// 		}
// 		return refreshedToken, nil
// 	}

// 	return tokenEntity, nil
// }

// func getValidMongoDbRealmTokenFromDatabase() (*entity.MongoDbRealmEntity, error) {
// 	miscColl := database.GetCollection("misc")

// 	filter := bson.M{"_id": "realm"}

// 	var token entity.MongoDbRealmEntity
// 	err := miscColl.FindOne(ctx, filter).Decode(&token)
// 	if err != nil {
// 		return nil, err
// 	}

// 	return &token, nil
// }

// func createMongoDbRealmAccessToken(mongoEntity *entity.MongoDbRealmEntity) (*entity.MongoDbRealmEntity, error) {
// 	publicAPIKey := os.Getenv("MONGO_REALM_USERNAME")
// 	privateAPIKey := os.Getenv("REALM_API_KEY")
// 	authURL := "https://services.cloud.mongodb.com/api/admin/v3.0/auth/providers/mongodb-cloud/login"
// 	body := map[string]string{
// 		"username": publicAPIKey,
// 		"apiKey":   privateAPIKey,
// 	}

// 	jsonData, err := json.Marshal(body)
// 	if err != nil {
// 		return nil, err
// 	}

// 	req, err := http.NewRequest("POST", authURL, bytes.NewBuffer(jsonData))
// 	if err != nil {
// 		return nil, err
// 	}
// 	req.Header.Set("Content-Type", "application/json")
// 	req.Header.Set("Accept", "application/json")

// 	client := &http.Client{}
// 	resp, err := client.Do(req)
// 	if err != nil {
// 		return nil, err
// 	}
// 	defer resp.Body.Close()

// 	var tokenResponse MongoDbRealmAccessTokenResponse
// 	if err := json.NewDecoder(resp.Body).Decode(&tokenResponse); err != nil {
// 		return nil, err
// 	}

// 	mongoEntity.AccessToken = tokenResponse.AccessToken
// 	mongoEntity.AccessToken = tokenResponse.RefreshToken
// 	mongoEntity.AccessTokenExpiryTime = time.Now().Add(time.Minute * 30).Unix()
// 	mongoEntity.RefreshTokenExpiryTime = time.Now().Add(time.Hour * 24 * 60).Unix()

// 	err = saveMongoDbRealmTokenToDatabase(mongoEntity)
// 	if err != nil {
// 		return nil, err
// 	}

// 	return mongoEntity, nil
// }

// func refreshMongoDbRealmAccessToken(mongoEntity *entity.MongoDbRealmEntity) (*entity.MongoDbRealmEntity, error) {
// 	authURL := "https://services.cloud.mongodb.com/api/admin/v3.0/auth/session"
// 	req, err := http.NewRequest("POST", authURL, nil)
// 	if err != nil {
// 		return nil, err
// 	}
// 	req.Header.Set("Authorization", "Bearer "+mongoEntity.RefreshToken)

// 	client := &http.Client{}
// 	resp, err := client.Do(req)
// 	if err != nil {
// 		return nil, err
// 	}
// 	defer resp.Body.Close()

// 	if resp.StatusCode != http.StatusCreated {
// 		return nil, fmt.Errorf("failed to refresh token: %s", resp.Status)
// 	}

// 	var tokenResponse RefreshMongoDbRealmAccessTokenResponse
// 	if err := json.NewDecoder(resp.Body).Decode(&tokenResponse); err != nil {
// 		return nil, err
// 	}

// 	mongoEntity.AccessToken = tokenResponse.AccessToken
// 	mongoEntity.AccessTokenExpiryTime = time.Now().Add(time.Minute * 30).Unix()
// 	mongoEntity.RefreshTokenExpiryTime = time.Now().Add(time.Hour * 24 * 60).Unix()

// 	err = saveMongoDbRealmTokenToDatabase(mongoEntity)
// 	if err != nil {
// 		return nil, err
// 	}

// 	return mongoEntity, nil
// }

// func saveMongoDbRealmTokenToDatabase(token *entity.MongoDbRealmEntity) error {
// 	miscColl := database.GetCollection("misc")

// 	filter := bson.M{"_id": "realm"}

// 	update := bson.M{
// 		"$set": token,
// 	}

// 	_, err := miscColl.UpdateOne(ctx, filter, update)
// 	return err
// }
