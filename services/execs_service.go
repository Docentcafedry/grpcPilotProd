package services

import (
	"context"
	"fmt"
	"grpc-prod/crud"
	eb "grpc-prod/proto/gen"
	"grpc-prod/utils"
	"log"
	"strconv"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	// "github.com/golang-jwt/jwt/v5"
)

// type Exec struct {
// 	Id                        primitive.ObjectID     `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty" bson:"_id,omitempty"`
// 	Name                      string                 `protobuf:"bytes,2,opt,name=name,proto3" json:"name,omitempty" bson:"name"`
// 	LastName                  string                 `protobuf:"bytes,3,opt,name=last_name,proto3" json:"last_name,omitempty" bson:"last_name"`
// 	Username                  string                 `protobuf:"bytes,4,opt,name=username,proto3" json:"username,omitempty" bson:"username"`
// 	Email                     string                 `protobuf:"bytes,5,opt,name=email,proto3" json:"email,omitempty" bson:"email"`
// 	Password                  string                 `protobuf:"bytes,6,opt,name=password,proto3" json:"password,omitempty" bson:"password"`
// 	PasswordChanged           string                 `protobuf:"bytes,7,opt,name=password_changed,proto3" json:"password_changed,omitempty" bson:"password_changed,omitempty"`
// 	CreatedAt                 string              `protobuf:"bytes,8,opt,name=created_at,proto3" json:"created_at,omitempty" bson:"created_at,omitempty"`
// 	ChangePasswordToken       string                 `protobuf:"bytes,9,opt,name=change_password_token,proto3" json:"change_password_token,omitempty" bson:"change_password_token,omitempty"`
// 	ChangePasswordTokenExpire string               `protobuf:"bytes,10,opt,name=change_password_token_expire,proto3" json:"change_password_token_expire,omitempty" bson:"change_password_token_expire,omitempty"`
// 	IsActive                  bool                   `protobuf:"varint,11,opt,name=is_active,proto3" json:"is_active,omitempty" bson:"is_active,omitempty"`
// }

type ExecsService struct {
	eb.UnimplementedExecsServer
	collection *mongo.Collection
}


func NewExecsService(collection *mongo.Collection) *ExecsService {
	return &ExecsService{collection: collection}
}


func (s *ExecsService) CreateExec(ctx context.Context, req *eb.CreateExecRequest) (*eb.CreateExecResponse, error) {

	exec := req.GetExec()


	if err := exec.Validate(); err != nil {
		log.Printf("Bad input: %v", err)
		return nil, status.Errorf(codes.InvalidArgument, "Bad input: %v", err)
	}

	res, err := crud.CreateExec(s.collection, ctx, exec)
	if err != nil {
		return nil, err
	}

	eid := res.InsertedID.(primitive.ObjectID).Hex()

	log.Printf("Student with id %s successfully created", eid)

	pbExec := utils.ConvertModelToProtoBuffModel(exec, &eb.ExecView{})

	pbExec.Id = eid

	return &eb.CreateExecResponse{Status: "success", Exec: pbExec}, nil
}

func (s *ExecsService) GetExec(ctx context.Context, req *eb.GetExecRequest) (*eb.GetExecResponse, error) {
	id, err := primitive.ObjectIDFromHex(req.GetExecId())
	if err != nil {
		log.Printf("Error while extracting id: %v", err)
		return nil, status.Errorf(codes.InvalidArgument, "Error while extracting id: %v", err)
	}

	res, err := crud.GetExec(s.collection, ctx, id)

	if err != nil {
		return nil, err
	}
	pbExec := utils.ConvertModelToProtoBuffModel(res, &eb.ExecView{})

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


	res, err := crud.GetExecs(s.collection, ctx, order, limit, page)

	if err != nil {
		return nil, err
	}

	return &eb.GetExecsResponse{Count: int64(res.TotalCount), Execs: res.Execs}, nil
}

func (s * ExecsService) UpdateExec(ctx context.Context, req * eb.UpdateExecRequest) (*eb.UpdateExecResponse, error) {
	id, err := primitive.ObjectIDFromHex(req.GetExecId())

	if err != nil {
		log.Printf("Invalid argiment: %v", err)
		return nil, status.Errorf(codes.InvalidArgument, "Invalid argiment: %v", err )
	}

	exec := req.GetExec()

	res, err := crud.UpdateExec(s.collection, ctx, exec, id)

	if err != nil {
		return nil, err
	}

	pbUpdatedExec := utils.ConvertModelToProtoBuffModel(res, &eb.ExecView{})

	log.Printf("Exec with id %s successfully updated", req.GetExecId())
	return &eb.UpdateExecResponse{Status: "success", Exec: pbUpdatedExec}, nil
}

func (s *ExecsService) DeleteExec(ctx context.Context, req *eb.DeleteExecRequest) (*eb.DeleteExecResponse, error) {
	id, err := primitive.ObjectIDFromHex(req.GetExecId())
	if err != nil {
		log.Printf("Invalid argument: %v", err)
		return nil, status.Errorf(codes.InvalidArgument, "Invalid argument: %v", err )
	}

	_, err = crud.DeleteExec(s.collection, ctx, id)

	if err != nil {
		return nil, err
	}


	log.Printf("Exec with id %s successfully deleted", req.GetExecId())

	return &eb.DeleteExecResponse{Status: "success"}, nil
}

func (s *ExecsService) Login(ctx context.Context, req *eb.LoginRequest) (*eb.LoginResponse, error) {
	email := req.GetEmail()
	password := req.GetPassword()

	res, err := crud.Login(s.collection, ctx, email, password)
	if err != nil {
		return nil, err
	}
	md := metadata.Pairs("Authorization", fmt.Sprintf("Bearer %s", res.Token))

	grpc.SetHeader(ctx, md)


	return &eb.LoginResponse{Status: "success", Token: res.Token, RefreshToken: res.Refresh_token}, nil


}

func (s *ExecsService) UpdatePassword(ctx context.Context, req *eb.UpdatePasswordRequest) (*eb.UpdatePasswordResponse, error) {

	new_password := req.GetNewPassword()
	confirmed_new_password := req.GetConfirmNewPassword()

	_, id, err := crud.UpdatePassword(s.collection, ctx, new_password, confirmed_new_password)

	if err != nil {
		return nil, err
	}

	log.Printf("Successsfully updated password for userId: %s", id)


	return &eb.UpdatePasswordResponse{Status: "success"}, nil

}

func (s *ExecsService) ForgotPasswordToken(ctx context.Context, req *eb.ForgotPasswordTokenRequest) (*eb.ForgotPasswordTokenResponse, error) {

	email := req.GetEmail()
	

	res, err := crud.ForgotPasswordToken(s.collection, ctx, email)
	if err != nil {
		return nil, err
	}

	log.Println("Successfully sended recovery message to user email!")


	return &eb.ForgotPasswordTokenResponse{Status: "success", Token: res.Token, Message: res.Message}, nil
}


func (s *ExecsService) ForgotPassword(ctx context.Context, req *eb.ForgotPasswordRequest) (* eb.ForgotPasswordResponse, error) {
	email := req.GetEmail()
	password := req.GetNewPassword()
	token := req.GetToken()


	_, err := crud.ForgotPassword(s.collection, ctx, email, password, token)

	if err != nil {
		return nil, err
	}
	log.Println("Successfully recovered exec password!")

	return &eb.ForgotPasswordResponse{Status: "success"}, nil

}

func (s *ExecsService) RefreshToken(ctx context.Context, req *eb.RefreshTokenRequest) (*eb.ResfreshTokenResponse, error) {
	refresh_token := req.GetRefreshToken()


	token, err := crud.RefreshToken(ctx, refresh_token)

	if err != nil {
		return nil, err
	}
	md := metadata.Pairs("Authorization", fmt.Sprintf("Bearer %s", token ))

	grpc.SetHeader(ctx, md)

	return &eb.ResfreshTokenResponse{Token: token}, nil
}

func (s *ExecsService) LogOut(ctx context.Context, req *eb.Empty) (*eb.LogOutResponse, error) {
	ctx = context.WithValue(ctx, "jwt_context", nil)
	md := metadata.Pairs("Authorization", "")

	grpc.SetHeader(ctx, md)

	return &eb.LogOutResponse{Status: "success"}, nil

}