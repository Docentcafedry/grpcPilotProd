package crud

import (
	"context"
	"grpc-prod/models"
	tb "grpc-prod/proto/gen"
	"grpc-prod/utils"

	"log"


	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ResponseStructTeachers struct {
		TotalCount int
		Teachers []*tb.Teacher
	}

type ResponseStructTeacherStudents struct {
		TotalCount int
		Students []models.Student
	}

func CreateTeacher(collection *mongo.Collection, ctx context.Context, teacher *tb.CreateTeacher) (*mongo.InsertOneResult, error) {

	var teacherModel models.Teacher

	teacherModel.LastName = teacher.LastName
	teacherModel.Name = teacher.Name
	teacherModel.Students = make([]models.Student, 0)
	
	res, err := collection.InsertOne(ctx, teacherModel)
	if err != nil {
		log.Printf("Error occured while inserting teacher: %v", err)
		return nil, status.Error(codes.Internal, "Error occured while inserting teacher")
	}

	res.InsertedID = res.InsertedID.(primitive.ObjectID).Hex()

	return res, nil
}


func GetTeachersOfStudent(collection *mongo.Collection, ctx context.Context, studentId primitive.ObjectID) (*ResponseStructTeachers, error) {
	var teachers []*tb.Teacher

	cursor, err := collection.Find(ctx, bson.M{"students._id": studentId})

	if err != nil {
		log.Printf("Error while trying to get list teachers: %v", err)
		return nil, status.Error(codes.Internal, "Error while trying to get list teachers")
	}

	for cursor.Next(ctx) {
		var teacher *models.Teacher
		if err := cursor.Decode(&teacher); err != nil {
			log.Printf("Error while trying to decode teacher: %v", err)
			return nil, status.Error(codes.Internal,"Error while trying to decode student")
		}

		pbTeacher := utils.ConvertModelToProtoBuffModel(teacher, &tb.Teacher{})


		teachers = append(teachers, pbTeacher)
	}

	if err := cursor.Err(); err != nil {
		log.Printf("Cursor error: %v", err)
		return nil, status.Error(codes.Internal,"Cursor error")
	}
	totalCount, err := collection.CountDocuments(ctx, bson.M{})
	if err != nil {
		log.Printf("Error while counting teachers: %v", err)
		return nil, status.Error(codes.Internal, "Error while counting teachers")
	}


	return &ResponseStructTeachers{TotalCount: int(totalCount), Teachers: teachers}, nil
}


func GetTeacherStudents(collection *mongo.Collection, ctx context.Context, teacherId primitive.ObjectID) (*ResponseStructTeacherStudents, error) {
	var teacher *models.Teacher
	err := collection.FindOne(ctx, bson.M{"_id": teacherId}).Decode(&teacher)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			log.Printf("Teacher not found: %v", err)
   			return nil, status.Error(codes.NotFound, "Teacher not found")
  		}
		log.Printf("Error while extracting teacher: %v", err)
		return nil, status.Error(codes.Internal, "Error while extracting teacher")
	}
	totalCount := len(teacher.Students)
	if err != nil {
		log.Printf("Error while counting student: %v", err)
		return nil, status.Error(codes.Internal, "Error while counting student")
	}



	return &ResponseStructTeacherStudents{TotalCount: int(totalCount), Students: teacher.Students}, nil
}


func GetTeacher(collection *mongo.Collection, ctx context.Context, teacherId primitive.ObjectID) (*models.Teacher, error) {
	var teacher *models.Teacher

	err := collection.FindOne(ctx, bson.M{"_id":teacherId}).Decode(&teacher)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			log.Printf("Teacher not found: %v", err)
   			return nil, status.Error(codes.NotFound, "Teacher not found")
  		}
		log.Printf("Error while extracting teacher: %v", err)
		return nil, status.Error(codes.Internal, "Error while extracting teacher")
	}
	return teacher, nil
}


func GetTeachers(collection *mongo.Collection, ctx context.Context, order tb.Order, limit int, page int) (*ResponseStructTeachers, error) {
	var teachers []*tb.Teacher

	opts := options.Find().SetSkip((int64(page) - 1) * int64(limit)).SetLimit(int64(limit)).SetSort(bson.D{{"name", order}})
	cursor, err := collection.Find(ctx, bson.M{}, opts)

	if err != nil {
		log.Printf("Error while trying to get list teachers: %v", err)
		return nil, status.Error(codes.Internal, "Error while trying to get list teachers")
	}

	for cursor.Next(ctx) {
		var teacher *models.Teacher
		if err := cursor.Decode(&teacher); err != nil {
			log.Printf("Error while trying to decode teacher: %v", err)
			return nil, status.Error(codes.Internal,"Error while trying to decode student")
		}

		pbTeacher := utils.ConvertModelToProtoBuffModel(teacher, &tb.Teacher{})


		teachers = append(teachers, pbTeacher)
	}

	if err := cursor.Err(); err != nil {
		log.Printf("Cursor error: %v", err)
		return nil, status.Error(codes.Internal,"Cursor error")
	}
	totalCount, err := collection.CountDocuments(ctx, bson.M{})
	if err != nil {
		log.Printf("Error while counting teachers: %v", err)
		return nil, status.Error(codes.Internal, "Error while counting teachers")
	}


	return &ResponseStructTeachers{TotalCount: int(totalCount), Teachers: teachers}, nil

}


func UpdateTeacher(collection *mongo.Collection, ctx context.Context, teacher *tb.CreateTeacher, teacherId primitive.ObjectID) (*models.Teacher, error) {
	update := bson.M{
		"name": teacher.GetName(),
		"last_name": teacher.GetLastName(),
	}

	filter := bson.M{
		"_id": teacherId,
	}

	result := collection.FindOneAndUpdate(ctx, filter, bson.M{"$set": update})


	var updatedTeacher *models.Teacher


	err := result.Decode(&updatedTeacher)

	if err != nil {

		if err == mongo.ErrNilDocument {
			log.Printf("Teacher not found: %v", err)
   			return nil, status.Error(codes.NotFound, "Teacher not found")
		}
		log.Printf("Error while decoding updated teacher: %v", err)
		return nil, status.Error(codes.Internal, "Error while decoding updated teacher")
	}

	updatedTeacher.Name = teacher.GetName()
	updatedTeacher.LastName = teacher.GetLastName()

	return updatedTeacher, nil
}

func DeleteTeacher(collection *mongo.Collection, ctx context.Context, teacherId primitive.ObjectID) (bool, error) {
	_, err := collection.DeleteOne(ctx, bson.M{"_id": teacherId})
	if err != nil {
		if err == mongo.ErrNoDocuments {
			log.Printf("Teacher not found: %v", err)
			return false, status.Error(codes.NotFound, "Teacher not found")
		} else {
			log.Printf("Error while deleting teacher: %v", err)
			return false, status.Error(codes.Internal, "Error while deleting teacher")
		}
	}

	return true, nil
}

func AddStudentToTeacher(collection, relatedCollection *mongo.Collection, ctx context.Context, studentId, teacherId primitive.ObjectID) (*models.Teacher, error) {

	var teacher *models.Teacher

	var student *models.Student
	err := relatedCollection.FindOne(ctx, bson.M{"_id": studentId}).Decode(&student)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			log.Printf("Student not found: %v", err)
   			return nil, status.Error(codes.NotFound, "Student not found")
  		}
		log.Printf("Error while extracting student: %v", err)
		return nil, status.Error(codes.Internal, "Error while extracting student")
	}

	err = collection.FindOne(ctx, bson.M{"_id": teacherId}).Decode(&teacher)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			log.Printf("Teacher not found: %v", err)
   			return nil, status.Error(codes.NotFound, "Teacher not found")
  		}
		log.Printf("Error while extracting teacher: %v", err)
		return nil, status.Error(codes.Internal, "Error while extracting teacher")
	}



	teacher.Students = append(teacher.Students, *student)


	updateTeacher := bson.M{
		"students": teacher.Students,
	}


	err = collection.FindOneAndUpdate(ctx, bson.M{"_id": teacherId}, bson.M{"$set": updateTeacher}).Err()

	
	if err != nil {
		if err == mongo.ErrNoDocuments {
			log.Printf("Teacher not found: %v", err)
   			return nil, status.Error(codes.NotFound, "Teacher not found")
  		}
		log.Printf("Error while updating teacher: %v", err)
		return nil, status.Error(codes.Internal, "Error while updating teacher")
	}


	return teacher, nil








}