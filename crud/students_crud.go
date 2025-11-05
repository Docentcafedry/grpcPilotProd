package crud

import (
	"context"
	"grpc-prod/models"
	sb "grpc-prod/proto/gen"
	"grpc-prod/utils"

	"log"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ResponseStructStudents struct {
		TotalCount int
		Students []*sb.Student
	}



func CreateStudent(collection *mongo.Collection, ctx context.Context, student *sb.CreateStudent) (*mongo.InsertOneResult, error) {

	var studentModel models.Student

	studentModel.LastName = student.LastName
	studentModel.Name = student.Name
	res, err := collection.InsertOne(ctx, studentModel)
	if err != nil {
		log.Printf("Error occured while inserting student: %v", err)
		return nil, status.Errorf(codes.Internal, "Error occured while inserting student: %v", err)
	}

	res.InsertedID = res.InsertedID.(primitive.ObjectID).Hex()

	return res, nil
}


func GetStudent(collection *mongo.Collection, ctx context.Context, studentId primitive.ObjectID) (*models.Student, error) {
	var student *models.Student

	err := collection.FindOne(ctx, bson.M{"_id":studentId}).Decode(&student)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			log.Printf("Student not found: %v", err)
   			return nil, status.Error(codes.NotFound, "Student not found")
  		}
		log.Printf("Error while extracting student: %v", err)
		return nil, status.Error(codes.Internal, "Error while extracting student")
	}
	return student, nil
}


func GetStudents(collection *mongo.Collection, ctx context.Context, order sb.Order, limit int, page int) (*ResponseStructStudents, error) {
	var students []*sb.Student

	opts := options.Find().SetSkip((int64(page) - 1) * int64(limit)).SetLimit(int64(limit)).SetSort(bson.D{{"name", order}})
	cursor, err := collection.Find(ctx, bson.M{}, opts)

	if err != nil {
		log.Printf("Error while trying to get list of students: %v", err)
		return nil, status.Error(codes.Internal, "Error while trying to get list of students")
	}

	for cursor.Next(ctx) {
		var student *models.Student
		if err := cursor.Decode(&student); err != nil {
			log.Printf("Error while trying to decode teacher: %v", err)
			return nil, status.Error(codes.Internal,"Error while trying to decode student")
		}

		pbStudent := utils.ConvertModelToProtoBuffModel(student, &sb.Student{})


		students = append(students, pbStudent)
	}

	if err := cursor.Err(); err != nil {
		log.Printf("Cursor error: %v", err)
		return nil, status.Error(codes.Internal,"Cursor error")
	}
	totalCount, err := collection.CountDocuments(ctx, bson.M{})
	if err != nil {
		log.Printf("Error while counting students: %v", err)
		return nil, status.Error(codes.Internal, "Error while counting students")
	}


	return &ResponseStructStudents{TotalCount: int(totalCount), Students: students}, nil

}


func UpdateStudent(collection *mongo.Collection, ctx context.Context, student *sb.UpdateStudent, studentId primitive.ObjectID) (*models.Student, error) {
	update := bson.M{
		"name": student.GetName(),
		"last_name": student.GetLastName(),
	}

	filter := bson.M{
		"_id": studentId,
	}

	result := collection.FindOneAndUpdate(ctx, filter, bson.M{"$set": update})

	var updatedStudent *models.Student


	err := result.Decode(&updatedStudent)

	if err != nil {

		if err == mongo.ErrNoDocuments {
			log.Printf("Student not found: %v", err)
			return nil, status.Error(codes.NotFound, "Student not found")
		}
		log.Printf("Error while decoding updated student: %v", err)
		return nil, status.Error(codes.Internal, "Error while decoding updated student")
	}

	updatedStudent.Name = student.GetName()
	updatedStudent.LastName = student.GetLastName()

	return updatedStudent, nil
}

func DeleteStudent(collection *mongo.Collection, ctx context.Context, studentId primitive.ObjectID) (bool, error) {
	_, err := collection.DeleteOne(ctx, bson.M{"_id": studentId})
	if err != nil {
		if err == mongo.ErrNoDocuments {
			log.Printf("Student not found: %v", err)
			return false, status.Error(codes.NotFound, "Student not found")
		} else {
			log.Printf("Error while deleting student: %v", err)
			return false, status.Error(codes.Internal, "Error while deleting student")
		}
	}

	return true, nil
}