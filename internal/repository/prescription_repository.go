package repository

import (
	"context"
	"errors"
	"time"

	"medcon/internal/db"
	"medcon/internal/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type PrescriptionRepository struct {
	collection *mongo.Collection
}

func NewPrescriptionRepository(mongoClient *db.MongoClient) *PrescriptionRepository {
	return &PrescriptionRepository{
		collection: mongoClient.Collection("prescriptions"),
	}
}

func (r *PrescriptionRepository) Create(ctx context.Context, prescription *models.Prescription) error {
	_, err := r.collection.InsertOne(ctx, prescription)
	return err
}

func (r *PrescriptionRepository) GetByID(ctx context.Context, id string) (*models.Prescription, error) {
	var prescription models.Prescription
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&prescription)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, err
	}
	return &prescription, nil
}

func (r *PrescriptionRepository) Update(ctx context.Context, id string, updates bson.M) error {
	updates["updated_at"] = time.Now()
	_, err := r.collection.UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$set": updates})
	return err
}

func (r *PrescriptionRepository) Delete(ctx context.Context, id string) error {
	_, err := r.collection.DeleteOne(ctx, bson.M{"_id": id})
	return err
}

func (r *PrescriptionRepository) List(ctx context.Context, filter bson.M, page, limit int, sortBy, sortOrder string) ([]*models.Prescription, int64, error) {
	opts := options.Find()
	opts.SetSkip(int64((page - 1) * limit))
	opts.SetLimit(int64(limit))

	sortDir := 1
	if sortOrder == "desc" {
		sortDir = -1
	}
	if sortBy == "" {
		sortBy = "created_at"
	}
	opts.SetSort(bson.D{{Key: sortBy, Value: sortDir}})

	total, err := r.collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var prescriptions []*models.Prescription
	if err := cursor.All(ctx, &prescriptions); err != nil {
		return nil, 0, err
	}

	return prescriptions, total, nil
}