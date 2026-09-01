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

type MedicalRecordRepository struct {
	collection *mongo.Collection
}

func NewMedicalRecordRepository(mongoClient *db.MongoClient) *MedicalRecordRepository {
	return &MedicalRecordRepository{
		collection: mongoClient.Collection("medical_records"),
	}
}

func (r *MedicalRecordRepository) Create(ctx context.Context, record *models.MedicalRecord) error {
	_, err := r.collection.InsertOne(ctx, record)
	return err
}

func (r *MedicalRecordRepository) GetByID(ctx context.Context, id string) (*models.MedicalRecord, error) {
	var record models.MedicalRecord
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&record)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, err
	}
	return &record, nil
}

func (r *MedicalRecordRepository) Update(ctx context.Context, id string, updates bson.M) error {
	updates["updated_at"] = time.Now()
	_, err := r.collection.UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$set": updates})
	return err
}

func (r *MedicalRecordRepository) Delete(ctx context.Context, id string) error {
	_, err := r.collection.DeleteOne(ctx, bson.M{"_id": id})
	return err
}

// AddSharedUser appends a practitioner's user ID to the record's shared_with list
func (r *MedicalRecordRepository) AddSharedUser(ctx context.Context, id, userID string) error {
	_, err := r.collection.UpdateOne(ctx,
		bson.M{"_id": id},
		bson.M{
			"$addToSet": bson.M{"shared_with": userID},
			"$set":      bson.M{"updated_at": time.Now()},
		},
	)
	return err
}

func (r *MedicalRecordRepository) List(ctx context.Context, filter bson.M, page, limit int, sortBy, sortOrder string) ([]*models.MedicalRecord, int64, error) {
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

	var records []*models.MedicalRecord
	if err := cursor.All(ctx, &records); err != nil {
		return nil, 0, err
	}

	return records, total, nil
}