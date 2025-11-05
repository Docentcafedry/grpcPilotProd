package utils

import (
	"fmt"
	"grpc-prod/models"
	sb "grpc-prod/proto/gen"
	"log"
	"math/rand"
	"os"
	"reflect"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/bson/primitive"

	// "go.mongodb.org/mongo-driver/bson/primitive"
	// "go.mongodb.org/mongo-driver/bson/primitive"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	return string(bytes), err

}

func ComparePasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

func getDotEnvVar(key string) ([]byte) {
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Error occured while loading .env file")
	}

	token := []byte(os.Getenv(key))

	return token
}

func GenerateToken(id, username string) (string) {
	expirationTime := time.Now().Add(5 * time.Minute).Format("2006-01-02 15:04:05")
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
	"id": id,
	"username": username,
	"expirationTime": expirationTime,
})
	secret := getDotEnvVar("SECRET")

	tokenString, err := token.SignedString(secret)

	if err != nil {
		log.Fatalf("Error occured while generating token: %v", err)
	}

	return tokenString


}


func GenerateRefreshToken(id, username string) (string) {
	expirationTime := time.Now().Add(30 * time.Minute).Format("2006-01-02 15:04:05")
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
	"id": id,
	"username": username,
	"expirationTime": expirationTime,
})
	secret := getDotEnvVar("REFRESH_SECRET")

	tokenString, err := token.SignedString(secret)

	if err != nil {
		log.Fatalf("Error occured while generating token: %v", err)
	}

	return tokenString


}


func VerifyToken(tokenString string) (*jwt.Token, error) {
	secret := getDotEnvVar("SECRET")

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return secret, nil
	})

	if err != nil {
		return nil, err
	}

	// Check if the token is valid
	if !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	// Return the verified token
	return token, nil
}


func VerifyRefreshToken(tokenString string) (*jwt.Token, error) {
	secret := getDotEnvVar("REFRESH_SECRET")

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return secret, nil
	})

	if err != nil {
		return nil, err
	}

	// Check if the token is valid
	if !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	// Return the verified token
	return token, nil
}

func GenerateRandomString(length int) string {
	rand.Seed(time.Now().UnixNano())

	var sb strings.Builder

	sb.Grow(length)

	for i := 0; i < length; i++ {
		sb.WriteByte(charset[rand.Intn(len(charset))])
	}
	return sb.String()
}

func ConvertListOfModelEntitiesToProtoBuffModel[M any, PBM any] (models []M, entity *PBM  ) ([]*PBM) {

	var entitiesPb []*PBM
	for i := 0; i < len(models); i++ {
		student := models[i]

		singlePb := ConvertModelToProtoBuffModel(&student, entity)

		entitiesPb = append(entitiesPb, singlePb)
	}

	return entitiesPb
}

func ConvertModelToProtoBuffModel[M any, PBM any] (model M, entity *PBM) (*PBM,) {
	modelVal := reflect.ValueOf(model).Elem()
	pbVal := reflect.ValueOf(entity).Elem()

	for i := 0; i < modelVal.NumField(); i++ {
		modelFieldValue := modelVal.Field(i)
		modelFieldName := modelVal.Type().Field(i).Name
		pbField := pbVal.FieldByName(modelFieldName)

		if modelFieldValue.Type() == reflect.TypeOf(primitive.ObjectID{}) {
			actualObjectID := reflect.ValueOf(modelFieldValue.Interface().(primitive.ObjectID).Hex()).String()
			if pbField.IsValid() && pbField.CanSet() {


				pbField.SetString(actualObjectID)
			}

			continue
    	}
		if modelFieldValue.Type() == reflect.TypeOf([]models.Student{}) {
			protoMessages := make([]*sb.Student, modelFieldValue.Len())

			for i := 0; i < modelFieldValue.Len(); i++  {
				fieldsStruct := modelFieldValue.Index(i).Interface().(models.Student)


				studentModel := &models.Student{Name: fieldsStruct.Name, Id: fieldsStruct.Id, LastName: fieldsStruct.LastName}

				protoMessages[i] = ConvertModelToProtoBuffModel(studentModel, &sb.Student{})

			}
			if pbField.IsValid() && pbField.CanSet() {
				pbField.Set(reflect.ValueOf(protoMessages))
			}

			continue
			}

		if pbField.IsValid() && pbField.CanSet() {
			pbField.Set(modelFieldValue)

			continue

		}
			 
		}


	return entity
}

// func GenereteStringForLog() (string) {
// 	pc, file, line, ok := runtime.Caller(1)
// 	if !ok {
//     	log.Fatalf("Error while generating log string")
// 		return fmt.Sprint("Error while generating log string")
// 	}
// 	return fmt.Sprintf("Called from %s, line #%d, func: %v\n",
//         	file, line, runtime.FuncForPC(pc).Name())
// }

// func GenerateInsertQuery(model interface{}) (string) {
// 	columns := ""
// 	placehorlers := ""

// 	modelType := reflect.TypeOf(model)

// 	for i := 0; i < modelType.NumField(); i++ {
// 		field := modelType.Field(i).Tag.Get("db")

// 		if field != "" && field != "id" {
// 			if columns != "" {
// 			columns += ", "
// 			placehorlers += ", "
// 		}
// 		columns += field 
// 		placehorlers += fmt.Sprintf("$%s", strconv.Itoa(i))
// 		}
// 	}

// 	queryString := fmt.Sprintf("INSERT INTO teachers (%s) VALUES (%s)", columns, placehorlers)

// 	fmt.Printf(queryString)

// 	return queryString
// }