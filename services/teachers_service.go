package services

import (
	"context"
	"grpc-prod/models"
	tb "grpc-prod/proto/gen"
	"grpc-prod/utils"
	"log"
	"strconv"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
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
	res, err := s.collection.InsertOne(ctx, teacher)
	if err != nil {
		log.Printf("Error occured while inserting teacher: %v", err)
		return nil, err
	}

	tid := res.InsertedID.(primitive.ObjectID).Hex()

	log.Printf("Teacher with id %s successfully created", tid)

	return &tb.CreateTeacherResponse{Status: "success", Teacher: &tb.Teacher{Id: tid, Name: teacher.Name, LastName: teacher.LastName}}, nil
}

func (s *TeacherService) GetTeacher(ctx context.Context, req *tb.GetTeacherRequest) (*tb.GetTeacherResponse, error) {
	id, err := primitive.ObjectIDFromHex(req.GetId())
	if err != nil {
		log.Printf("Error while extracting id: %v", err)
		return nil, status.Errorf(codes.InvalidArgument, "Error while extracting id: %v")
	}
	var teacher models.Teacher

	err = s.collection.FindOne(ctx, bson.M{"_id":id}).Decode(&teacher)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			log.Printf("Teacher not found: %v", err)
   			return nil, status.Errorf(codes.NotFound, "Task not found")
  		}
		log.Printf("Error while extracting teacher: %v", err)
		return nil, status.Errorf(codes.Internal, "Error while extracting teacher: %v", err)
	}
	pbTeacher := utils.ConvertModelToProtoBuffModel(teacher, &tb.Teacher{})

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

	var teachers []*tb.Teacher

	opts := options.Find().SetSkip((int64(page) - 1) * int64(limit)).SetLimit(int64(limit)).SetSort(bson.D{{"name", order}})
	cursor, err := s.collection.Find(ctx, bson.M{}, opts)

	if err != nil {
		log.Printf("Error while trying to get list teachers: %v", err)
		return nil, status.Errorf(codes.Internal, "Error while trying to get list teachers: %v", err)
	}

	for cursor.Next(ctx) {
		var teacher models.Teacher
		if err := cursor.Decode(&teacher); err != nil {
			log.Printf("Error while trying to decode teacher: %v", err)
			return nil, status.Errorf(codes.Internal,"Error while trying to decode student: %v", err )
		}

		pbTeacher := utils.ConvertModelToProtoBuffModel(teacher, &tb.Teacher{})


		teachers = append(teachers, pbTeacher)
	}

	if err := cursor.Err(); err != nil {
		log.Printf("Cursor error: %v", err)
		return nil, status.Errorf(codes.Internal,"Cursor error: %v", err )
	}
	totalCount, err := s.collection.CountDocuments(ctx, bson.M{})
	if err != nil {
		log.Printf("Error while counting teachers: %v", err)
		return nil, status.Errorf(codes.Internal, "Error while counting teachers: %v", err )
	}

	return &tb.GetTeachersResponse{Count: totalCount, Teachers: teachers}, nil
}

func (s * TeacherService) UpdateTeacher(ctx context.Context, req * tb.UpdateTeacherRequest) (*tb.UpdateTeacherResponse, error) {
	id, err := primitive.ObjectIDFromHex(req.GetId())

	if err != nil {
		log.Printf("Invalid argument: %v", err)
		return nil, status.Errorf(codes.InvalidArgument, "Invalid argument: %v", err )
	}

	teacher := req.GetTeacher()

	update := bson.M{
		"name": teacher.GetName(),
		"last_name": teacher.GetLastName(),
	}

	filter := bson.M{
		"_id": id,
	}

	result := s.collection.FindOneAndUpdate(ctx, filter, bson.M{"$set": update})

	var updatedTeacher models.Teacher


	err = result.Decode(&updatedTeacher)

	updatedTeacher.Name = teacher.GetName()
	updatedTeacher.LastName = teacher.GetLastName()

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

	_, err = s.collection.DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		if err == mongo.ErrNoDocuments {
			log.Printf("Teacher not found: %v", err)
			return nil, status.Errorf(codes.NotFound, "Teacher not found: %v", err)
		} else {
			log.Printf("Error while deleting teacher: %v", err)
			return nil, status.Errorf(codes.Internal, "Error while deleting teacher: %v", err)
		}
	}

	log.Printf("Teacher with id %s successfully deleted", id)

	return &tb.DeleteTeacherResponse{Status: "success"}, nil
}