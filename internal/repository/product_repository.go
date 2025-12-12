package repository

import (
    "context"
    "product-management-system/internal/models"
    "go.mongodb.org/mongo-driver/bson"
    "go.mongodb.org/mongo-driver/bson/primitive"
    "go.mongodb.org/mongo-driver/mongo"
)

type ProductRepository struct {
    Collection *mongo.Collection
}

func NewProductRepository(db *mongo.Database) *ProductRepository {
    return &ProductRepository{
        Collection: db.Collection("products"),
    }
}

func (r *ProductRepository) Create(ctx context.Context, product *models.Product) (*mongo.InsertOneResult, error) {
    return r.Collection.InsertOne(ctx, product)
}

func (r *ProductRepository) GetAll(ctx context.Context) ([]models.Product, error) {
    cursor, err := r.Collection.Find(ctx, bson.M{})
    if err != nil {
        return nil, err
    }
    defer cursor.Close(ctx)

    var products []models.Product
    if err = cursor.All(ctx, &products); err != nil {
        return nil, err
    }
    return products, nil
}

func (r *ProductRepository) GetByID(ctx context.Context, id primitive.ObjectID) (*models.Product, error) {
    var product models.Product
    err := r.Collection.FindOne(ctx, bson.M{"_id": id}).Decode(&product)
    if err != nil {
        return nil, err
    }
    return &product, nil
}

func (r *ProductRepository) Update(ctx context.Context, id primitive.ObjectID, input *models.ProductInput) (*mongo.UpdateResult, error) {
    updateData := bson.M{"$set": bson.M{
        "name": input.Name,
        "description": input.Description,
        "price": input.Price,
        "stock": input.Stock,
    }}
    return r.Collection.UpdateOne(ctx, bson.M{"_id": id}, updateData)
}

func (r *ProductRepository) Delete(ctx context.Context, id primitive.ObjectID) (*mongo.DeleteResult, error) {
    return r.Collection.DeleteOne(ctx, bson.M{"_id": id})
}