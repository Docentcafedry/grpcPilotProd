package crud

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"grpc-prod/models"
	eb "grpc-prod/proto/gen"
	"grpc-prod/utils"

	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	gomail "gopkg.in/mail.v2"
)

type ResponseStructExecs struct {
		TotalCount int
		Execs [] *eb.ExecView 
	}


type LoginStruct struct {
	Token string
	Refresh_token string
}

type ForgotPasswordTokenStruct struct {
	Token string
	Message string
}


func CreateExec(collection *mongo.Collection, ctx context.Context, exec *eb.CreateExec) (*mongo.InsertOneResult, error) {
	var extendedExec models.Exec
	hash, _ := utils.HashPassword(exec.Password)

	extendedExec.Name = exec.Name
	extendedExec.LastName = exec.LastName
	extendedExec.Email = exec.Email
	extendedExec.Username = exec.Username
	extendedExec.Password = hash
	extendedExec.IsActive = true
	extendedExec.CreatedAt = time.Now().Format("2006-01-02 15:04:05")

	res, err := collection.InsertOne(ctx, extendedExec)
	if err != nil {
		log.Printf("Error occured while inserting exec: %v", err)
		return nil, status.Error(codes.Internal, "Error occured while inserting exec")
	}

	return res, nil
}


func GetExec(collection *mongo.Collection, ctx context.Context, execId primitive.ObjectID) (*models.ExecView, error) {
	var exec *models.ExecView

	err := collection.FindOne(ctx, bson.M{"_id":execId}).Decode(&exec)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			log.Printf("Exec not found: %v", err)
   			return nil, status.Error(codes.NotFound, "Exec not found")
  		}
		log.Printf("Error while extracting exec: %v", err)
		return nil, status.Error(codes.Internal, "Error while extracting exec")
	}

	return exec, nil
}


func GetExecs(collection *mongo.Collection, ctx context.Context, order eb.Order, limit int, page int) (*ResponseStructExecs, error) {
	var execs []*eb.ExecView

	opts := options.Find().SetSkip((int64(page) - 1) * int64(limit)).SetLimit(int64(limit)).SetSort(bson.D{{"name", order}})
	cursor, err := collection.Find(ctx, bson.M{}, opts)

	if err != nil {
		log.Printf("Error while trying to get list of execs: %v", err)
		return nil, status.Errorf(codes.Internal, "Error while trying to get list of execs: %v", err)
	}

	for cursor.Next(ctx) {
		var exec *models.ExecView

		if err := cursor.Decode(&exec); err != nil {
			log.Printf("Error while trying to decode exec: %v", err)
			return nil, status.Error(codes.Internal,"Error while trying to decode exec")
		}

		pbExec := utils.ConvertModelToProtoBuffModel(exec, &eb.ExecView{})

		execs = append(execs, pbExec)
	}

	if err := cursor.Err(); err != nil {
		log.Printf("Cursor error: %v", err)
		return nil, status.Error(codes.Internal,"Cursor error")
	}
	totalCount, err := collection.CountDocuments(ctx, bson.M{})
	if err != nil {
		log.Printf("Error while counting execs: %v", err)
		return nil, status.Error(codes.Internal, "Error while counting execs")
	}

	return &ResponseStructExecs{TotalCount: int(totalCount), Execs: execs}, nil
}

func UpdateExec(collection *mongo.Collection, ctx context.Context, exec *eb.ExecView, execId primitive.ObjectID) (*models.ExecView, error) {
	update := bson.M{
		"name": exec.GetName(),
		"last_name": exec.GetLastName(),
		"email": exec.GetEmail(),
		"username": exec.GetUsername(),
	}

	filter := bson.M{
		"_id": execId,
	}

	result := collection.FindOneAndUpdate(ctx, filter, bson.M{"$set": update})

	var updatedExec *models.ExecView


	err := result.Decode(&updatedExec)



	if err != nil {

		if err == mongo.ErrNoDocuments {
			log.Printf("Exec not found: %v", err)
			return nil, status.Error(codes.NotFound, "Exec not found")

		}
		log.Printf("Error while decoding updated exec: %v",err)
		return nil, status.Error(codes.Internal, "Error while decoding updated exec")
	}

	updatedExec.Name = exec.GetName()
	updatedExec.LastName = exec.GetLastName()
	updatedExec.Email = exec.Email
	updatedExec.Username = exec.Username

	return updatedExec, nil
}

func DeleteExec(collection *mongo.Collection, ctx context.Context, execId primitive.ObjectID) (bool, error) {
	_, err := collection.DeleteOne(ctx, bson.M{"_id": execId})
	if err != nil {
		if err == mongo.ErrNoDocuments {
			log.Printf("Exec not found: %v", err)
			return false, status.Error(codes.NotFound, "Exec not found")
		} else {
			log.Printf("Error while deleting exec: %v", err)
			return false, status.Error(codes.Internal, "Error while deleting exec")
		}
	}

	return true, nil


}

func Login(collection *mongo.Collection, ctx context.Context, email string, password string) (*LoginStruct, error) {
	var exec models.Exec

	err := collection.FindOne(ctx, bson.M{"email":email}).Decode(&exec)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			log.Printf("Exec not found: %v", err)
   			return nil, status.Error(codes.NotFound, "Exec not found")
  		}
		log.Printf("Error while extracting exec: %v", err)
		return nil, status.Error(codes.Internal, "Error while extracting exec")
	}



	validPassword := utils.ComparePasswordHash(password, exec.Password)

	if !validPassword {
		log.Println("Bad credentiials")
		return nil, status.Error(codes.Unauthenticated, "Bad credentials")
	}


	token := utils.GenerateToken(exec.Id.Hex(), exec.Username)
	refreshToken := utils.GenerateRefreshToken(exec.Id.Hex(), exec.Username)

	return &LoginStruct{Token: token, Refresh_token: refreshToken}, nil
}

func UpdatePassword(collection *mongo.Collection, ctx context.Context, new_password string, confirmed_new_password string) (bool, string, error) {
	if new_password != confirmed_new_password {
		log.Println("Passwords don't mutch!")
		return false, "", status.Error(codes.InvalidArgument, "Passwords don't mutch!")
	}

	new_hashed_password, err := utils.HashPassword(new_password)

	if err != nil {
		log.Println("Error while hashing new password!")
		return false, "", status.Error(codes.Internal, "Error while hashing new password!")
	}

	jwt_context := ctx.Value("jwt_context").(jwt.MapClaims)
	id, _:= primitive.ObjectIDFromHex(jwt_context["id"].(string))

	password_changed_time := time.Now().Format("2006-01-02 15:04:05")



	update := bson.M{
		"password": new_hashed_password,
		"password_changed": password_changed_time,
	}

	filter := bson.M{
		"_id": id,
	}

	_, err = collection.FindOneAndUpdate(ctx, filter, bson.M{"$set": update}).Raw()

	if err != nil {
		if err == mongo.ErrNoDocuments {
			log.Printf("Exec not found: %v", err)
   			return false, "", status.Error(codes.NotFound, "Exec not found")
  		}
		log.Printf("Error while extracting and updating exec password: %v", err)
		return false, "", status.Error(codes.Internal, "Error while extracting and updating exec password")
	}

	return true, id.Hex(), nil
}

func ForgotPasswordToken(collection *mongo.Collection, ctx context.Context, email string) (*ForgotPasswordTokenStruct, error) {
	reset_token := utils.GenerateRandomString(12)

	expireTime := time.Now().Add(time.Minute * 60).Format("2006-01-02 15:04:05")
	hashedToken, err := utils.HashPassword(reset_token)

	if err != nil {
		log.Printf("Error while hashing reset token: %v", err)
		return nil, status.Error(codes.Internal, "Error while hashing reset token")
	}


	update := bson.M{
		"change_password_token": hashedToken,
		"change_password_token_expire": expireTime,
	}

	filter := bson.M{
		"email": email,
	}

	_, err = collection.FindOneAndUpdate(ctx, filter, bson.M{"$set": update}).Raw()

	if err != nil {
		if err == mongo.ErrNoDocuments {
			log.Printf("Exec not found: %v", err)
   			return nil, status.Error(codes.NotFound, "Exec not found")
  		}
		log.Printf("Error while extracting and updating exec password recovery token: %v", err)
		return nil, status.Error(codes.Internal, "Error while extracting and updating exec password recovery token")
	}
	log.Println("Successfully generate token")

	msg := fmt.Sprintf("You or someone of your name requested password reset procedure for your account. If it was you, just make grpc call to grpc://localhost:50051 and pick ForgotPassword method with your token: %s, else simply ignore this message", reset_token)
	
	
	message := gomail.NewMessage()

    // Set email headers
    message.SetHeader("From", "docent@demomailtrap.com")
    message.SetHeader("To", "docentcafedry@protonmail.com")
    message.SetHeader("Subject", "Password reset procedure")

    // Set email body
    message.SetBody("text/plain", msg)

    // Set up the SMTP dialer
    dialer := gomail.NewDialer("live.smtp.mailtrap.io", 587, "api", os.Getenv("SMTPTOKEN"))

    // Send the email
    if err := dialer.DialAndSend(message); err != nil {
        fmt.Println("Error:", err)
        panic(err)
    } else {
        fmt.Println("Email sent successfully!")
    }

	return &ForgotPasswordTokenStruct{Token: reset_token, Message: msg}, nil
}

func ForgotPassword(collection *mongo.Collection, ctx context.Context, email, password, token string) (bool, error) {
	var exec models.Exec

	err := collection.FindOne(ctx, bson.M{"email": email}).Decode(&exec)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			log.Printf("Exec not found: %v", err)
   			return false, status.Error(codes.NotFound, "Exec not found")
  		}
		log.Printf("Error while extracting exec: %v", err)
		return false, status.Error(codes.Internal, "Error while extracting exec")
	
	}
	
	ok := utils.ComparePasswordHash(token, exec.ChangePasswordToken)

	if !ok {
		log.Println("Bad token")
		return false, status.Error(codes.InvalidArgument, "Bad token")
	}

	currentTime := time.Now()

	parsedExpireRecoveryTokenTime, err := time.Parse("2006-01-02 15:04:05", exec.ChangePasswordTokenExpire)
	if err != nil {
		log.Println("Error parsing time:", err)
		return false, status.Error(codes.Internal, "Error parsing time")
	}

	if currentTime.After(parsedExpireRecoveryTokenTime) {
		log.Println("Recovery token expiration time expired!")
		return false, status.Error(codes.InvalidArgument,"Recovery token expiration time expired!" )
	}

	hashedPassword, err := utils.HashPassword(password)
	if err != nil {
		log.Printf("Error while hashing password for reset: %v", err)
		return false, status.Error(codes.Internal, "Error while hashing password for reset")
	}

	update := bson.M{
		"password": hashedPassword,
		"password_changed": time.Now().Format("2006-01-02 15:04:05"),
		"change_password_token": "",
		"change_password_token_expire": "",
	}

	filter := bson.M{
		"email": email,

	}

	err = collection.FindOneAndUpdate(ctx, filter, bson.M{"$set": update}).Err()

	if err != nil {
		if err == mongo.ErrNoDocuments {
			log.Printf("Exec not found: %v", err)
   			return false, status.Error(codes.NotFound, "Exec not found")
  		}
		log.Printf("Error while extracting and aupdating exec during password recovery and removing change password token attrs: %v", err)
		return false, status.Error(codes.Internal, "Error while extracting and aupdating exec during password recovery and removing change password token attrs")
	}

	return true, nil

}

func RefreshToken(ctx context.Context, refresh_token string) (string, error) {
	verifiedToken, err := utils.VerifyRefreshToken(refresh_token)

	if err != nil {
		log.Printf("Error verifying token: %v", err)
		return "", status.Error(codes.Unauthenticated, "Error verifying token")
	}

	claims := verifiedToken.Claims.(jwt.MapClaims)


	expirationTokenTime := claims["expirationTime"].(string)


	currentTime := time.Now()

	parsedExpireTokenTime, err := time.Parse("2006-01-02 15:04:05", expirationTokenTime)

	if err != nil {
		log.Println("Error parsing time:", err)
		return "", status.Errorf(codes.Internal, "Error parsing time: %v", err)
	}

	if currentTime.After(parsedExpireTokenTime) {
		log.Println("JWT token expiration time expired!")
		return "", status.Error(codes.Unauthenticated,"JWT token expiration time expired!" )
	}

	id, ok := claims["id"].(string)
	if !ok {
		log.Println("Error extracting user id from JWT Claims")
		return "", status.Error(codes.Unauthenticated,"Error extracting user id from JWT Claims" )
	}
	username, ok := claims["username"].(string)

	if !ok {
		log.Println("Error extracting username from JWT Claims")
		return "", status.Error(codes.Unauthenticated,"Error extracting username id from JWT Claims" )
	}

	token := utils.GenerateToken(id, username)

	return token, nil

}