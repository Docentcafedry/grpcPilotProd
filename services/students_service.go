package services

import (
	"context"
	"grpc-prod/crud"
	sb "grpc-prod/proto/gen"
	"grpc-prod/utils"
	"log"
	"strconv"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type StudentsService struct {
	sb.UnimplementedStudentsServer
	collection *mongo.Collection
	relatedCollection *mongo.Collection
}



func NewStudentsService(collection *mongo.Collection) *StudentsService {
	return &StudentsService{collection: collection}
}


func (s *StudentsService) CreateStudent(ctx context.Context, req *sb.CreateStudentRequest) (*sb.CreateStudentResponse, error) {
	student := req.GetStudent()

	if err := student.Validate(); err != nil {
		log.Printf("Bad input: %v", err)
		return nil, status.Errorf(codes.InvalidArgument, "Bad input: %v", err)
	}
	res, err := crud.CreateStudent(s.collection, ctx, student)

	if err != nil {
		return nil, err
	}

	log.Printf("Student with id %s successfully created", res.InsertedID)

	return &sb.CreateStudentResponse{Status: "success", Student: &sb.Student{Id: res.InsertedID.(string), Name: student.Name, LastName: student.LastName}}, nil
}

func (s *StudentsService) GetStudent(ctx context.Context, req *sb.GetStudentRequest) (*sb.GetStudentResponse, error) {
	id, err := primitive.ObjectIDFromHex(req.GetId())
	if err != nil {
		log.Printf("Error while extracting id: %v", err)
		return nil, status.Errorf(codes.InvalidArgument, "Error while extracting id: %v")
	}

	student, err := crud.GetStudent(s.collection, ctx, id)

	if err != nil {
		return nil, err
	}

	pbStudent := utils.ConvertModelToProtoBuffModel(student, &sb.Student{} )


	return &sb.GetStudentResponse{Student: pbStudent}, nil
}
func (s *StudentsService) GetStudents(ctx context.Context, req *sb.GetStudentsRequest) (*sb.GetStudentsResponse, error) {
	order := req.GetOrder()
	page, _ := strconv.Atoi(req.GetPage())
	limit, _ := strconv.Atoi(req.GetLimit())

	if string(order) == "ASC" {
		order = 1
	} else {
		order = -1
	}

	res, err := crud.GetStudents(s.collection, ctx, order, limit, page)
	if err != nil {
		return nil, err
	}

	return &sb.GetStudentsResponse{Count: int64(res.TotalCount), Students: res.Students}, nil
}

func (s * StudentsService) UpdateStudent(ctx context.Context, req * sb.UpdateStudentRequest) (*sb.UpdateStudentResponse, error) {
	id, err := primitive.ObjectIDFromHex(req.GetId())

	if err != nil {
		log.Printf("Invalid argiment: %v", err)
		return nil, status.Errorf(codes.InvalidArgument, "Invalid argiment: %v", err )
	}

	student := req.GetStudent()

	updatedStudent, err := crud.UpdateStudent(s.collection, ctx, student, id)

	if err != nil {
		return nil, err
	}

	pbUpdatedStudent := utils.ConvertModelToProtoBuffModel(updatedStudent, &sb.Student{})

	log.Printf("Student with id %s successfully updated", id)
	return &sb.UpdateStudentResponse{Status: "success", Student: pbUpdatedStudent}, nil
}

func (s *StudentsService) DeleteStudent(ctx context.Context, req *sb.DeleteStudentRequest) (*sb.DeleteStudentResponse, error) {
	id, err := primitive.ObjectIDFromHex(req.GetId())
	if err != nil {
		log.Printf("Invalid argument: %v", err)
		return nil, status.Errorf(codes.InvalidArgument, "Invalid argument: %v", err )
	}

	_, err = crud.DeleteStudent(s.collection, ctx, id)

	if err != nil {
		return nil, err
	}

	log.Printf("Student with id %s successfully deleted", id)

	return &sb.DeleteStudentResponse{Status: "success"}, nil
}

