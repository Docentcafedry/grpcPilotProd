package services

import (
	"context"
	tb "grpc-prod/proto/gen"
	"grpc-prod/utils"
	"grpc-prod/crud"
	"log"
	"strconv"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type TeacherService struct {
	tb.UnimplementedTeachersServer
	collection *mongo.Collection
}


func NewTeacherService(collection *mongo.Collection) *TeacherService {
 return &TeacherService{collection: collection}
}

func (s *TeacherService) CreateTeacher(ctx context.Context, req *tb.CreateTeacherRequest) (*tb.CreateTeacherResponse, error) {
	teacher := req.GetTeacher()

	if err := teacher.Validate(); err != nil {
		log.Printf("Bad input: %v", err)
		return nil, status.Errorf(codes.InvalidArgument, "Bad input: %v", err)
	}
	res, _ := crud.CreateTeacher(s.collection, ctx, teacher)

	log.Printf("Teacher with id %s successfully created", res.InsertedID)

	return &tb.CreateTeacherResponse{Status: "success", Teacher: &tb.Teacher{Id: res.InsertedID.(string), Name: teacher.Name, LastName: teacher.LastName}}, nil
}

func (s *TeacherService) GetTeacher(ctx context.Context, req *tb.GetTeacherRequest) (*tb.GetTeacherResponse, error) {
	id, err := primitive.ObjectIDFromHex(req.GetId())
	if err != nil {
		log.Printf("Error while extracting id: %v", err)
		return nil, status.Errorf(codes.InvalidArgument, "Error while extracting id: %v", err)
	}

	teacher, _ := crud.GetTeacher(s.collection, ctx, id)

	pbTeacher := utils.ConvertModelToProtoBuffModel(teacher, &tb.Teacher{})
	log.Printf("Successfully extracted teacher with id: %s", teacher.Id)

	return &tb.GetTeacherResponse{Teacher: pbTeacher}, nil
}
func (s *TeacherService) GetTeachers(ctx context.Context, req *tb.GetTeachersRequest) (*tb.GetTeachersResponse, error) {
	order := req.GetOrder()
	page, _ := strconv.Atoi(req.GetPage())
	limit, _ := strconv.Atoi(req.GetLimit())

	if string(order) == "ASC" {
		order = 1
	} else {
		order = -1
	}

	teachersStruct, _ := crud.GetTeachers(s.collection, ctx, order, limit, page)

	return &tb.GetTeachersResponse{Count: int64(teachersStruct.TotalCount), Teachers: teachersStruct.Teachers}, nil
}

func (s * TeacherService) UpdateTeacher(ctx context.Context, req * tb.UpdateTeacherRequest) (*tb.UpdateTeacherResponse, error) {
	id, err := primitive.ObjectIDFromHex(req.GetId())

	if err != nil {
		log.Printf("Invalid argument: %v", err)
		return nil, status.Errorf(codes.InvalidArgument, "Invalid argument: %v", err )
	}

	teacher := req.GetTeacher()

	updatedTeacher, _ := crud.UpdateTeacher(s.collection, ctx, teacher, id)

	pbUpdatedTeacher := utils.ConvertModelToProtoBuffModel(updatedTeacher, &tb.Teacher{})

	log.Printf("Teacher with id %s successfully updated", id)


	if err != nil {
		log.Printf("Error while decoding updated teacher: %v",err)
		return nil, status.Errorf(codes.Internal, "Error while decoding updated teacher: %v",err )
	}
	return &tb.UpdateTeacherResponse{Status: "success", Teacher: pbUpdatedTeacher}, nil
}

func (s *TeacherService) DeleteTeacher(ctx context.Context, req *tb.DeleteTeacherRequest) (*tb.DeleteTeacherResponse, error) {
	id, err := primitive.ObjectIDFromHex(req.GetId())
	if err != nil {
		log.Printf("Invalid argument: %v", err)
		return nil, status.Errorf(codes.InvalidArgument, "Invalid argument: %v", err )
	}

	crud.DeleteTeacher(s.collection, ctx, id)

	log.Printf("Teacher with id %s successfully deleted", id)

	return &tb.DeleteTeacherResponse{Status: "success"}, nil
}