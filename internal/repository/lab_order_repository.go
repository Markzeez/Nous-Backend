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

type LabOrderRepository struct {
	collection *mongo.Collection
}

func NewLabOrderRepository(mongoClient *db.MongoClient) *LabOrderRepository {
	return &LabOrderRepository{
		collection: mongoClient.Collection("lab_orders"),
	}
}

func (r *LabOrderRepository) Create(ctx context.Context, order *models.LabOrder) error {
	_, err := r.collection.InsertOne(ctx, order)
	return err
}

func (r *LabOrderRepository) GetByID(ctx context.Context, id string) (*models.LabOrder, error) {
	var order models.LabOrder
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&order)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, err
	}
	return &order, nil
}

func (r *LabOrderRepository) Update(ctx context.Context, id string, updates bson.M) error {
	updates["updated_at"] = time.Now()
	_, err := r.collection.UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$set": updates})
	return err
}

func (r *LabOrderRepository) Delete(ctx context.Context, id string) error {
	_, err := r.collection.DeleteOne(ctx, bson.M{"_id": id})
	return err
}

func (r *LabOrderRepository) List(ctx context.Context, filter bson.M, page, limit int, sortBy, sortOrder string) ([]*models.LabOrder, int64, error) {
	opts := options.Find()
	opts.SetSkip(int64((page - 1) * limit))
	opts.SetLimit(int64(limit))

	sortDir := 1
	if sortOrder == "desc" {
		sortDir = -1
	}
	if sortBy == "" {
		sortBy = "requested_at"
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

	var orders []*models.LabOrder
	if err := cursor.All(ctx, &orders); err != nil {
		return nil, 0, err
	}

	return orders, total, nil
}