package main

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"log"
	"net"
	"net/http"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"google.golang.org/grpc"

	pb "go-api-benchmarking/feature"
)

// Feature struct for MongoDB and JSON
type Feature struct {
	Name     string `bson:"name" json:"name"`
	Location Point  `bson:"location" json:"location"`
}

// Point struct for coordinates
type Point struct {
	Latitude  float64 `bson:"latitude" json:"latitude"`
	Longitude float64 `bson:"longitude" json:"longitude"`
}

// featureServer implements gRPC service
type featureServer struct {
	pb.UnimplementedFeatureServiceServer
	db *mongo.Collection
}

// GetFeature fetches feature by name
func (s *featureServer) GetFeature(ctx context.Context, req *pb.GetFeatureRequest) (*pb.GetFeatureResponse, error) {
	var f Feature
	err := s.db.FindOne(ctx, bson.M{"name": req.Name}).Decode(&f)
	if err != nil {
		return nil, err
	}
	return &pb.GetFeatureResponse{
		Feature: &pb.Feature{
			Name:     f.Name,
			Location: &pb.Point{Latitude: f.Location.Latitude, Longitude: f.Location.Longitude},
		},
	}, nil
}

// handleFeatureRequest serves HTTP/HTTPS requests
func handleFeatureRequest(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	var f Feature
	err := db.FindOne(r.Context(), bson.M{"name": name}).Decode(&f)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(f)
}

var db *mongo.Collection

func main() {
	// MongoDB setup
	clientOptions := options.Client().ApplyURI("mongodb://localhost:27017/")
	client, err := mongo.Connect(context.TODO(), clientOptions)
	if err != nil {
		log.Fatal(err)
	}
	db = client.Database("testdb").Collection("features")

	// Seed sample data
	_, err = db.InsertOne(context.TODO(), bson.M{
		"name":     "test-feature",
		"location": bson.M{"latitude": 37.7749, "longitude": -122.4194},
	})
	if err != nil {
		log.Println("Sample data insert skipped:", err)
	}

	// gRPC server (port 50051)
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatal(err)
	}
	s := grpc.NewServer()
	pb.RegisterFeatureServiceServer(s, &featureServer{db: db})
	go func() {
		log.Fatal(s.Serve(lis))
	}()
	log.Println("gRPC server on :50051")

	// HTTP/HTTPS server (8080 for HTTP/1, HTTP/2; 8443 for HTTPS)
	server := &http.Server{
		Addr:    ":8443",
		Handler: nil,
		TLSConfig: &tls.Config{
			MinVersion: tls.VersionTLS12,
		},
	}
	http.HandleFunc("/feature", handleFeatureRequest)
	go func() {
		log.Println("HTTP server on :8080")
		log.Fatal(http.ListenAndServe(":8080", nil))
	}()
	log.Println("HTTPS server on :8443")
	log.Fatal(server.ListenAndServeTLS("cert.pem", "key.pem"))
}
