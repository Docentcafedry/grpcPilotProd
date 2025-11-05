package services

import (
	"context"
	"grpc-prod/crud"
	tb "grpc-prod/proto/gen"
	"grpc-prod/utils"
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
	relatedCollection *mongo.Collection
}


func NewTeacherService(collection, relatedCollection *mongo.Collection) *TeacherService {
 return &TeacherService{collection: collection, relatedCollection: relatedCollection}
}

func (s *TeacherService) GetTeachersOfStudent(ctx context.Context, req *tb.GetTeachersOfStudentRequest) (*tb.GetTeachersOfStudentResponse, error) {
	studentId, err := primitive.ObjectIDFromHex(req.GetStudentId())
	if err != nil {
		log.Printf("Error while extracting id: %v", err)
		return nil, status.Errorf(codes.InvalidArgument, "Error while extracting id: %v", err)
	}

	teachers, err := crud.GetTeachersOfStudent(s.collection, ctx, studentId)

	if err != nil {
		return nil, err
	}

	return &tb.GetTeachersOfStudentResponse{Teachers: teachers.Teachers}, nil

}

func (s *TeacherService) AddStudentToTeacher(ctx context.Context, req *tb.AddStudentToTeacherRequest) (*tb.AddStudentToTeacherResponse, error) {
	teacherId, _ := primitive.ObjectIDFromHex(req.GetTeacherId())
	studentId, _ := primitive.ObjectIDFromHex(req.GetStudentId())


	updatedTeacher, err := crud.AddStudentToTeacher(s.collection, s.relatedCollection, ctx, studentId, teacherId)

	if err != nil {
		return nil, err
	}

	updatedTeacherPb := utils.ConvertModelToProtoBuffModel(updatedTeacher, &tb.Teacher{})

	return &tb.AddStudentToTeacherResponse{Teacher: updatedTeacherPb}, nil



}

func (s *TeacherService) GetTeacherStudents(ctx context.Context, req *tb.GetTeacherStudentsRequest) (*tb.GetTeacherStudentsResponse, error) {

	id, err := primitive.ObjectIDFromHex(req.GetTeacherId())
	if err != nil {
		log.Printf("Error while extracting id: %v", err)
		return nil, status.Errorf(codes.InvalidArgument, "Error while extracting id: %v", err)
	}

	teacherStudents, err := crud.GetTeacherStudents(s.collection, ctx, id)
	
	if err != nil {
		return nil, err
	}

	students := utils.ConvertListOfModelEntitiesToProtoBuffModel(teacherStudents.Students, &tb.Student{})


	
	return &tb.GetTeacherStudentsResponse{Count: int64(teacherStudents.TotalCount), Students: students}, nil

}

func (s *TeacherService) CreateTeacher(ctx context.Context, req *tb.CreateTeacherRequest) (*tb.CreateTeacherResponse, error) {
	teacher := req.GetTeacher()


	if err := teacher.Validate(); err != nil {
		log.Printf("Bad input: %v", err)
		return nil, status.Errorf(codes.InvalidArgument, "Bad input: %v", err)
	}
	res, err := crud.CreateTeacher(s.collection, ctx, teacher)
	if err != nil {
		return nil, err
	}

	log.Printf("Teacher with id %s successfully created", res.InsertedID)

	return &tb.CreateTeacherResponse{Status: "success", Teacher: &tb.Teacher{Id: res.InsertedID.(string), Name: teacher.Name, LastName: teacher.LastName}}, nil
}

func (s *TeacherService) GetTeacher(ctx context.Context, req *tb.GetTeacherRequest) (*tb.GetTeacherResponse, error) {
	id, err := primitive.ObjectIDFromHex(req.GetTeacherId())
	if err != nil {
		log.Printf("Error while extracting id: %v", err)
		return nil, status.Errorf(codes.InvalidArgument, "Error while extracting id: %v", err)
	}

	teacher, err := crud.GetTeacher(s.collection, ctx, id)
	if err != nil {
		return nil, err
	}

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

	teachersStruct, err := crud.GetTeachers(s.collection, ctx, order, limit, page)

	if err != nil {
		return nil, err
	}

	return &tb.GetTeachersResponse{Count: int64(teachersStruct.TotalCount), Teachers: teachersStruct.Teachers}, nil
}

func (s * TeacherService) UpdateTeacher(ctx context.Context, req * tb.UpdateTeacherRequest) (*tb.UpdateTeacherResponse, error) {
	id, err := primitive.ObjectIDFromHex(req.GetTeacherId())

	if err != nil {
		log.Printf("Invalid argument: %v", err)
		return nil, status.Errorf(codes.InvalidArgument, "Invalid argument: %v", err )
	}

	teacher := req.GetTeacher()

	updatedTeacher, err := crud.UpdateTeacher(s.collection, ctx, teacher, id)

	if err != nil {
		return nil, err
	}

	pbUpdatedTeacher := utils.ConvertModelToProtoBuffModel(updatedTeacher, &tb.Teacher{})

	log.Printf("Teacher with id %s successfully updated", id)

	return &tb.UpdateTeacherResponse{Status: "success", Teacher: pbUpdatedTeacher}, nil
}

func (s *TeacherService) DeleteTeacher(ctx context.Context, req *tb.DeleteTeacherRequest) (*tb.DeleteTeacherResponse, error) {
	id, err := primitive.ObjectIDFromHex(req.GetTeacherId())
	if err != nil {
		log.Printf("Invalid argument: %v", err)
		return nil, status.Errorf(codes.InvalidArgument, "Invalid argument: %v", err )
	}

	_, err = crud.DeleteTeacher(s.collection, ctx, id)

	if err != nil {
		return nil, err
	}

	log.Printf("Teacher with id %s successfully deleted", id)

	return &tb.DeleteTeacherResponse{Status: "success"}, nil
}