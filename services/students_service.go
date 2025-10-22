package services

import (
	"context"
	"grpc-prod/models"
	sb "grpc-prod/proto/gen"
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

type StudentsService struct {
	sb.UnimplementedStudentsServer
	collection *mongo.Collection
}


func NewStudentsService(collection *mongo.Collection) *StudentsService {
	return &StudentsService{collection: collection}
}


func (s *StudentsService) CreateStudent(ctx context.Context, req *sb.CreateStudentRequest) (*sb.CreateStudentResponse, error) {
	student := req.GetStudent()
	log.Println(student)
	

	if err := student.Validate(); err != nil {
		log.Printf("Bad input: %v", err)
		return nil, status.Errorf(codes.InvalidArgument, "Bad input: %v", err)
	}
	res, err := s.collection.InsertOne(ctx, student)
	if err != nil {
		log.Printf("Error occured while inserting student: %v", err)
		return nil, err
	}

	sid := res.InsertedID.(primitive.ObjectID).Hex()

	log.Printf("Student with id %s successfully created", sid)

	return &sb.CreateStudentResponse{Status: "success", Student: &sb.Student{Id: sid, Name: student.Name, LastName: student.LastName}}, nil
}

func (s *StudentsService) GetStudent(ctx context.Context, req *sb.GetStudentRequest) (*sb.GetStudentResponse, error) {
	id, err := primitive.ObjectIDFromHex(req.GetId())
	if err != nil {
		log.Printf("Error while extracting id: %v", err)
		return nil, status.Errorf(codes.InvalidArgument, "Error while extracting id: %v")
	}

	var modelStudent models.Student


	err = s.collection.FindOne(ctx, bson.M{"_id":id}).Decode(&modelStudent)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			log.Printf("Student not found: %v", err)
   			return nil, status.Errorf(codes.NotFound, "Task not found")
  		}
		log.Printf("Error while extracting student: %v", err)
		return nil, status.Errorf(codes.Internal, "Error while extracting student: %v", err)
	}
	// student.Id = id.Hex()

	pbStudent := utils.ConvertModelToProtoBuffModel(modelStudent, &sb.Student{} )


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

	var students []*sb.Student

	opts := options.Find().SetSkip((int64(page) - 1) * int64(limit)).SetLimit(int64(limit)).SetSort(bson.D{{"name", order}})
	cursor, err := s.collection.Find(ctx, bson.M{}, opts)

	if err != nil {
		log.Printf("Error while trying to get list students: %v", err)
		return nil, status.Errorf(codes.Internal, "Error while trying to get list students: %v", err)
	}

	for cursor.Next(ctx) {
		var student models.Student

		if err := cursor.Decode(&student); err != nil {
			log.Printf("Error while trying to decode student: %v", err)
			return nil, status.Errorf(codes.Internal,"Error while trying to decode student: %v", err )
		}


		pbStudent := utils.ConvertModelToProtoBuffModel(student, &sb.Student{})

		students = append(students, pbStudent)
	}

	if err := cursor.Err(); err != nil {
		log.Printf("Cursor error: %v", err)
		return nil, status.Errorf(codes.Internal,"Cursor error: %v", err )
	}
	totalCount, err := s.collection.CountDocuments(ctx, bson.M{})
	if err != nil {
		log.Printf("Error while counting students: %v", err)
		return nil, status.Errorf(codes.Internal, "Error while counting students: %v", err )
	}

	return &sb.GetStudentsResponse{Count: totalCount, Students: students}, nil
}

func (s * StudentsService) UpdateStudent(ctx context.Context, req * sb.UpdateStudentRequest) (*sb.UpdateStudentResponse, error) {
	id, err := primitive.ObjectIDFromHex(req.GetId())

	if err != nil {
		log.Printf("Invalid argiment: %v", err)
		return nil, status.Errorf(codes.InvalidArgument, "Invalid argiment: %v", err )
	}

	student := req.GetStudent()

	update := bson.M{
		"name": student.GetName(),
		"last_name": student.GetLastName(),
	}

	filter := bson.M{
		"_id": id,
	}

	result := s.collection.FindOneAndUpdate(ctx, filter, bson.M{"$set": update})

	var updatedStudent models.Student


	err = result.Decode(&updatedStudent)



	if err != nil {
		log.Printf("Error while decoding updated student: %v",err)
		return nil, status.Errorf(codes.Internal, "Error while decoding updated student: %v",err )
	}

	updatedStudent.Name = student.GetName()
	updatedStudent.LastName = student.GetLastName()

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

	_, err = s.collection.DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		if err == mongo.ErrNoDocuments {
			log.Printf("Student not found: %v", err)
			return nil, status.Errorf(codes.NotFound, "Student not found: %v", err)
		} else {
			log.Printf("Error while deleting student: %v", err)
			return nil, status.Errorf(codes.Internal, "Error while deleting student: %v", err)
		}
	}

	log.Printf("Student with id %s successfully deleted", id)

	return &sb.DeleteStudentResponse{Status: "success"}, nil
}

