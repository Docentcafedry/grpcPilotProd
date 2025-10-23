package services

import (
	"context"
	"fmt"
	"grpc-prod/models"
	eb "grpc-prod/proto/gen"
	"grpc-prod/utils"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	gomail "gopkg.in/mail.v2"
	// "github.com/golang-jwt/jwt/v5"
)

type Exec struct {
	Id                        primitive.ObjectID     `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty" bson:"_id,omitempty"`
	Name                      string                 `protobuf:"bytes,2,opt,name=name,proto3" json:"name,omitempty" bson:"name"`
	LastName                  string                 `protobuf:"bytes,3,opt,name=last_name,proto3" json:"last_name,omitempty" bson:"last_name"`
	Username                  string                 `protobuf:"bytes,4,opt,name=username,proto3" json:"username,omitempty" bson:"username"`
	Email                     string                 `protobuf:"bytes,5,opt,name=email,proto3" json:"email,omitempty" bson:"email"`
	Password                  string                 `protobuf:"bytes,6,opt,name=password,proto3" json:"password,omitempty" bson:"password"`
	PasswordChanged           string                 `protobuf:"bytes,7,opt,name=password_changed,proto3" json:"password_changed,omitempty" bson:"password_changed,omitempty"`
	CreatedAt                 string              `protobuf:"bytes,8,opt,name=created_at,proto3" json:"created_at,omitempty" bson:"created_at,omitempty"`
	ChangePasswordToken       string                 `protobuf:"bytes,9,opt,name=change_password_token,proto3" json:"change_password_token,omitempty" bson:"change_password_token,omitempty"`
	ChangePasswordTokenExpire string               `protobuf:"bytes,10,opt,name=change_password_token_expire,proto3" json:"change_password_token_expire,omitempty" bson:"change_password_token_expire,omitempty"`
	IsActive                  bool                   `protobuf:"varint,11,opt,name=is_active,proto3" json:"is_active,omitempty" bson:"is_active,omitempty"`
}

type ExecsService struct {
	eb.UnimplementedExecsServer
	collection *mongo.Collection
}


func NewExecsService(collection *mongo.Collection) *ExecsService {
	return &ExecsService{collection: collection}
}


func (s *ExecsService) CreateExec(ctx context.Context, req *eb.CreateExecRequest) (*eb.CreateExecResponse, error) {

	exec := req.GetExec()

	var extendedExec Exec

	if err := exec.Validate(); err != nil {
		log.Printf("Bad input: %v", err)
		return nil, status.Errorf(codes.InvalidArgument, "Bad input: %v", err)
	}

	hash, _ := utils.HashPassword(exec.Password)

	extendedExec.Name = exec.Name
	extendedExec.LastName = exec.LastName
	extendedExec.Email = exec.Email
	extendedExec.Username = exec.Username
	extendedExec.Password = hash
	extendedExec.IsActive = true
	extendedExec.CreatedAt = time.Now().Format("2006-01-02 15:04:05")

	res, err := s.collection.InsertOne(ctx, extendedExec)
	if err != nil {
		log.Printf("Error occured while inserting exec: %v", err)
		return nil, err
	}

	eid := res.InsertedID.(primitive.ObjectID).Hex()

	log.Printf("Student with id %s successfully created", eid)

	pbExec := utils.ConvertModelToProtoBuffModel(exec, &eb.ExecView{})

	return &eb.CreateExecResponse{Status: "success", Exec: pbExec}, nil
}

func (s *ExecsService) GetExec(ctx context.Context, req *eb.GetExecRequest) (*eb.GetExecResponse, error) {
	id, err := primitive.ObjectIDFromHex(req.GetId())
	if err != nil {
		log.Printf("Error while extracting id: %v", err)
		return nil, status.Errorf(codes.InvalidArgument, "Error while extracting id: %v", err)
	}
	var exec models.ExecView

	err = s.collection.FindOne(ctx, bson.M{"_id":id}).Decode(&exec)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			log.Printf("Exec not found: %v", err)
   			return nil, status.Errorf(codes.NotFound, "Exec not found")
  		}
		log.Printf("Error while extracting exec: %v", err)
		return nil, status.Errorf(codes.Internal, "Error while extracting exec: %v", err)
	}
	pbExec := utils.ConvertModelToProtoBuffModel(exec, &eb.ExecView{})

	return &eb.GetExecResponse{Exec: pbExec}, nil
}

func (s *ExecsService) GetExecs(ctx context.Context, req *eb.GetExecsRequest) (*eb.GetExecsResponse, error) {
	order := req.GetOrder()
	page, _ := strconv.Atoi(req.GetPage())
	limit, _ := strconv.Atoi(req.GetLimit())

	if string(order) == "ASC" {
		order = 1
	} else {
		order = -1
	}

	var execs []*eb.ExecView

	opts := options.Find().SetSkip((int64(page) - 1) * int64(limit)).SetLimit(int64(limit)).SetSort(bson.D{{"name", order}})
	cursor, err := s.collection.Find(ctx, bson.M{}, opts)

	if err != nil {
		log.Printf("Error while trying to get list of execs: %v", err)
		return nil, status.Errorf(codes.Internal, "Error while trying to get list of execs: %v", err)
	}

	for cursor.Next(ctx) {
		var exec models.ExecView

		if err := cursor.Decode(&exec); err != nil {
			log.Printf("Error while trying to decode exec: %v", err)
			return nil, status.Errorf(codes.Internal,"Error while trying to decode exec: %v", err )
		}

		pbExec := utils.ConvertModelToProtoBuffModel(exec, &eb.ExecView{})

		execs = append(execs, pbExec)
	}

	if err := cursor.Err(); err != nil {
		log.Printf("Cursor error: %v", err)
		return nil, status.Errorf(codes.Internal,"Cursor error: %v", err )
	}
	totalCount, err := s.collection.CountDocuments(ctx, bson.M{})
	if err != nil {
		log.Printf("Error while counting execs: %v", err)
		return nil, status.Errorf(codes.Internal, "Error while counting execs: %v", err )
	}

	return &eb.GetExecsResponse{Count: totalCount, Execs: execs}, nil
}

func (s * ExecsService) UpdateExec(ctx context.Context, req * eb.UpdateExecRequest) (*eb.UpdateExecResponse, error) {
	id, err := primitive.ObjectIDFromHex(req.GetId())

	if err != nil {
		log.Printf("Invalid argiment: %v", err)
		return nil, status.Errorf(codes.InvalidArgument, "Invalid argiment: %v", err )
	}

	exec := req.GetExec()

	update := bson.M{
		"name": exec.GetName(),
		"last_name": exec.GetLastName(),
		"email": exec.GetEmail(),
		"username": exec.GetUsername(),
	}

	filter := bson.M{
		"_id": id,
	}

	result := s.collection.FindOneAndUpdate(ctx, filter, bson.M{"$set": update})

	var updatedExec models.ExecView


	err = result.Decode(&updatedExec)



	if err != nil {
		log.Printf("Error while decoding updated exec: %v",err)
		return nil, status.Errorf(codes.Internal, "Error while decoding updated exec: %v",err )
	}

	updatedExec.Name = exec.GetName()
	updatedExec.LastName = exec.GetLastName()
	updatedExec.Email = exec.Email
	updatedExec.Username = exec.Username

	pbUpdatedExec := utils.ConvertModelToProtoBuffModel(updatedExec, &eb.ExecView{})

	log.Printf("Exec with id %s successfully updated", req.GetId())
	return &eb.UpdateExecResponse{Status: "success", Exec: pbUpdatedExec}, nil
}

func (s *ExecsService) DeleteExec(ctx context.Context, req *eb.DeleteExecRequest) (*eb.DeleteExecResponse, error) {
	id, err := primitive.ObjectIDFromHex(req.GetId())
	if err != nil {
		log.Printf("Invalid argument: %v", err)
		return nil, status.Errorf(codes.InvalidArgument, "Invalid argument: %v", err )
	}

	_, err = s.collection.DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		if err == mongo.ErrNoDocuments {
			log.Printf("Exec not found: %v", err)
			return nil, status.Errorf(codes.NotFound, "Exec not found: %v", err)
		} else {
			log.Printf("Error while deleting exec: %v", err)
			return nil, status.Errorf(codes.Internal, "Error while deleting exec: %v", err)
		}
	}

	log.Printf("Exec with id %s successfully deleted", req.GetId())

	return &eb.DeleteExecResponse{Status: "success"}, nil
}

func (s *ExecsService) Login(ctx context.Context, req *eb.LoginRequest) (*eb.LoginResponse, error) {
	email := req.GetEmail()
	password := req.GetPassword()

	var exec Exec

	err := s.collection.FindOne(ctx, bson.M{"email":email}).Decode(&exec)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			log.Printf("Exec not found: %v", err)
   			return nil, status.Errorf(codes.NotFound, "Exec not found")
  		}
		log.Printf("Error while extracting exec: %v", err)
		return nil, status.Errorf(codes.Internal, "Error while extracting exec: %v", err)
	}



	validPassword := utils.ComparePasswordHash(password, exec.Password)

	if !validPassword {
		log.Println("Bad credentiials")
		return nil, status.Error(codes.InvalidArgument, "Bad credentials")
	}


	token := utils.GenerateToken(exec.Id.Hex(), exec.Username)
	refreshToken := utils.GenerateRefreshToken(exec.Id.Hex(), exec.Username)

	md := metadata.Pairs("Authorization", fmt.Sprintf("Bearer %s", token))

	grpc.SetHeader(ctx, md)


	return &eb.LoginResponse{Status: "success", Token: token, RefreshToken: refreshToken}, nil


}

func (s *ExecsService) UpdatePassword(ctx context.Context, req *eb.UpdatePasswordRequest) (*eb.UpdatePasswordResponse, error) {

	new_password := req.GetNewPassword()
	confirmed_new_password := req.GetConfirmNewPassword()

	if new_password != confirmed_new_password {
		log.Println("Passwords don't mutch!")
		return nil, status.Error(codes.InvalidArgument, "Passwords don't mutch!")
	}

	new_hashed_password, err := utils.HashPassword(new_password)

	if err != nil {
		log.Println("Error while hashing new password!")
		return nil, status.Error(codes.Internal, "Error while hashing new password!")
	}

	jwt_context := ctx.Value("jwt_context").(jwt.MapClaims)
	id := jwt_context["id"]

	password_changed_time := time.Now().Format("2006-01-02 15:04:05")



	update := bson.M{
		"password": new_hashed_password,
		"password_changed": password_changed_time,
	}

	filter := bson.M{
		"_id": id,
	}

	_, err = s.collection.FindOneAndUpdate(ctx, filter, bson.M{"$set": update}).Raw()

	if err != nil {
		if err == mongo.ErrNoDocuments {
			log.Printf("Exec not found: %v", err)
   			return nil, status.Errorf(codes.NotFound, "Exec not found")
  		}
		log.Printf("Error while extracting and updating exec password: %v", err)
		return nil, status.Errorf(codes.Internal, "Error while extracting and updating exec password: %v", err)
	}

	log.Printf("Successsfully updated password for userId: %s", id)


	return &eb.UpdatePasswordResponse{Status: "success"}, nil

}

func (s *ExecsService) ForgotPasswordToken(ctx context.Context, req *eb.ForgotPasswordTokenRequest) (*eb.ForgotPasswordTokenResponse, error) {

	email := req.GetEmail()
	

	reset_token := utils.GenerateRandomString(12)

	expireTime := time.Now().Add(time.Minute * 60).Format("2006-01-02 15:04:05")
	hashedToken, err := utils.HashPassword(reset_token)

	if err != nil {
		log.Printf("Error while hashing reset token: %v", err)
		return nil, status.Errorf(codes.Internal, "Error while hashing reset token: %v", err )
	}


	update := bson.M{
		"change_password_token": hashedToken,
		"change_password_token_expire": expireTime,
	}

	filter := bson.M{
		"email": email,
	}

	_, err = s.collection.FindOneAndUpdate(ctx, filter, bson.M{"$set": update}).Raw()

	if err != nil {
		if err == mongo.ErrNoDocuments {
			log.Printf("Exec not found: %v", err)
   			return nil, status.Errorf(codes.NotFound, "Exec not found")
  		}
		log.Printf("Error while extracting and updating exec password recovery token: %v", err)
		return nil, status.Errorf(codes.Internal, "Error while extracting and updating exec password recovery token: %v", err)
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

	log.Println("Successfully sended recovery message to user email!")


	return &eb.ForgotPasswordTokenResponse{Status: "success", Token: reset_token, Message: msg}, nil
}


func (s *ExecsService) ForgotPassword(ctx context.Context, req *eb.ForgotPasswordRequest) (* eb.ForgotPasswordResponse, error) {
	email := req.GetEmail()
	password := req.GetNewPassword()
	token := req.GetToken()


	var exec Exec

	err := s.collection.FindOne(ctx, bson.M{"email": email}).Decode(&exec)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			log.Printf("Exec not found: %v", err)
   			return nil, status.Errorf(codes.NotFound, "Exec not found")
  		}
		log.Printf("Error while extracting exec: %v", err)
		return nil, status.Errorf(codes.Internal, "Error while extracting exec: %v", err)
	
	}
	
	ok := utils.ComparePasswordHash(token, exec.ChangePasswordToken)

	if !ok {
		log.Println("Bad token")
		return nil, status.Error(codes.InvalidArgument, "Bad token")
	}

	currentTime := time.Now()

	parsedExpireRecoveryTokenTime, err := time.Parse("2006-01-02 15:04:05", exec.ChangePasswordTokenExpire)
	if err != nil {
		log.Println("Error parsing time:", err)
		return nil, status.Errorf(codes.Internal, "Error parsing time: %v", err)
	}

	if currentTime.After(parsedExpireRecoveryTokenTime) {
		log.Println("Recovery token expiration time expired!")
		return nil, status.Error(codes.InvalidArgument,"Recovery token expiration time expired!" )
	}

	hashedPassword, err := utils.HashPassword(password)
	if err != nil {
		log.Printf("Error while hashing password for reset: %v", err)
		return nil, status.Errorf(codes.Internal, "Error while hashing password for reset: %v", err )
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

	err = s.collection.FindOneAndUpdate(ctx, filter, bson.M{"$set": update}).Err()

	if err != nil {
		if err == mongo.ErrNoDocuments {
			log.Printf("Exec not found: %v", err)
   			return nil, status.Errorf(codes.NotFound, "Exec not found")
  		}
		log.Printf("Error while extracting and aupdating exec during password recovery and removing change password token attrs: %v", err)
		return nil, status.Errorf(codes.Internal, "Error while extracting and aupdating exec during password recovery and removing change password token attrs: %v", err)
	}

	log.Println("Successfully recovered exec password!")

	return &eb.ForgotPasswordResponse{Status: "success"}, nil

}

func (s *ExecsService) RefreshToken(ctx context.Context, req *eb.RefreshTokenRequest) (*eb.ResfreshTokenResponse, error) {
	refresh_token := req.GetRefreshToken()


	verifiedToken, err := utils.VerifyRefreshToken(refresh_token)

	if err != nil {
		log.Printf("Error verifying token: %v", err)
		return nil, status.Errorf(codes.Unauthenticated, "Error verifying token: %v", err)
	}

	claims := verifiedToken.Claims.(jwt.MapClaims)


	expirationTokenTime := claims["expirationTime"].(string)


	currentTime := time.Now()

	parsedExpireTokenTime, err := time.Parse("2006-01-02 15:04:05", expirationTokenTime)

	if err != nil {
		log.Println("Error parsing time:", err)
		return nil, status.Errorf(codes.Internal, "Error parsing time: %v", err)
	}

	if currentTime.After(parsedExpireTokenTime) {
		log.Println("JWT token expiration time expired!")
		return nil, status.Error(codes.Unauthenticated,"JWT token expiration time expired!" )
	}

	id := claims["id"].(string)
	username := claims["username"].(string)

	token := utils.GenerateToken(id, username)

	md := metadata.Pairs("Authorization", fmt.Sprintf("Bearer %s", token ))

	grpc.SetHeader(ctx, md)

	return &eb.ResfreshTokenResponse{Token: token}, nil
}