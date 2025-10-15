package services

import (
	"context"
	eb "grpc-prod/proto/gen"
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

type ExecsService struct {
	eb.UnimplementedExecsServer
	collection *mongo.Collection
}


func NewExecsService(collection *mongo.Collection) *ExecsService {
	return &ExecsService{collection: collection}
}


func (s *ExecsService) CreateExec(ctx context.Context, req *eb.CreateExecRequest) (*eb.CreateExecResponse, error) {

	exec := req.GetExec()

	var extendedExec eb.Exec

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

	res, err := s.collection.InsertOne(ctx, extendedExec)
	if err != nil {
		log.Printf("Error occured while inserting exec: %v", err)
		return nil, err
	}

	eid := res.InsertedID.(primitive.ObjectID).Hex()

	log.Printf("Student with id %s successfully created", eid)

	return &eb.CreateExecResponse{Status: "success", Exec: &eb.ExecView{Id: eid, Name: exec.Name, LastName: exec.LastName, Username: exec.Username, Email: exec.Email}}, nil
}

func (s *ExecsService) GetExec(ctx context.Context, req *eb.GetExecRequest) (*eb.GetExecResponse, error) {
	id, err := primitive.ObjectIDFromHex(req.GetId())
	if err != nil {
		log.Printf("Error while extracting id: %v", err)
		return nil, status.Errorf(codes.InvalidArgument, "Error while extracting id: %v", err)
	}
	var exec *eb.ExecView

	err = s.collection.FindOne(ctx, bson.M{"_id":id}).Decode(&exec)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			log.Printf("Exec not found: %v", err)
   			return nil, status.Errorf(codes.NotFound, "Exec not found")
  		}
		log.Printf("Error while extracting exec: %v", err)
		return nil, status.Errorf(codes.Internal, "Error while extracting exec: %v", err)
	}
	exec.Id = id.Hex()

	return &eb.GetExecResponse{Exec: exec}, nil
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
		var exec *eb.ExecView
		elements, _ := cursor.Current.Elements()
		id := elements[0].Value().ObjectID().Hex()

		if err := cursor.Decode(&exec); err != nil {
			log.Printf("Error while trying to decode exec: %v", err)
			return nil, status.Errorf(codes.Internal,"Error while trying to decode exec: %v", err )
		}

		exec.Id = id

		execs = append(execs, exec)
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

	var updatedExec *eb.Exec


	err = result.Decode(&updatedExec)



	if err != nil {
		log.Printf("Error while decoding updated exec: %v",err)
		return nil, status.Errorf(codes.Internal, "Error while decoding updated exec: %v",err )
	}

	updatedExec.Id = req.Id
	updatedExec.Name = exec.GetName()
	updatedExec.LastName = exec.GetLastName()
	updatedExec.Email = exec.Email
	updatedExec.Username = exec.Username

	log.Printf("Exec with id %s successfully updated", req.GetId())
	return &eb.UpdateExecResponse{Status: "success", Exec: &eb.ExecView{Id: updatedExec.Id, LastName: updatedExec.LastName, Name: updatedExec.Name, Username: updatedExec.Username, Email: updatedExec.Email}}, nil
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