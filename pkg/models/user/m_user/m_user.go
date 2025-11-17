package m_user

import (
	"context"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type User struct {
	ID               primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	SupabaseUserID   string             `bson:"supabase_user_id" json:"supabaseUserId"`
	Email            string             `bson:"email" json:"email"`
	FirstName        string             `bson:"first_name" json:"firstName"`
	LastName         string             `bson:"last_name" json:"lastName"`
	Role             string             `bson:"role" json:"role"` // candidate, recruiter, company, hush_admin
	Phone            string             `bson:"phone,omitempty" json:"phone,omitempty"`
	ProfileCompleted bool               `bson:"profile_completed" json:"profileCompleted"`
	IsActive         bool               `bson:"is_active" json:"isActive"`
	CreatedAt        time.Time          `bson:"created_at" json:"createdAt"`
	UpdatedAt        time.Time          `bson:"updated_at" json:"updatedAt"`
}

var collection *mongo.Collection

const COLLECTION = "users"

var DATABASE string

func init() {
	DATABASE = os.Getenv("MONGO_DB")
	if DATABASE == "" {
		DATABASE = "hush"
	}
}

func SetCollection(c *mongo.Collection) {
	collection = c
}

// Create new user
func Create(user *User) error {
	if user.ID.IsZero() {
		user.ID = primitive.NewObjectID()
	}
	user.IsActive = true
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()

	_, err := collection.InsertOne(context.Background(), user)
	return err
}

// Get user by ID
func Get(id primitive.ObjectID) (*User, error) {
	var user User
	err := collection.FindOne(context.Background(), bson.M{
		"_id":       id,
		"is_active": true,
	}).Decode(&user)
	return &user, err
}

// GetBySupabaseID gets user by Supabase ID
func GetBySupabaseID(supabaseID string) (*User, error) {
	var user User
	err := collection.FindOne(context.Background(), bson.M{
		"supabase_user_id": supabaseID,
		"is_active":        true,
	}).Decode(&user)
	return &user, err
}

// GetByEmail gets user by email
func GetByEmail(email string) (*User, error) {
	var user User
	err := collection.FindOne(context.Background(), bson.M{
		"email":     email,
		"is_active": true,
	}).Decode(&user)
	return &user, err
}

// Exists checks if user exists by email
func Exists(email string) (bool, error) {
	count, err := collection.CountDocuments(context.Background(), bson.M{
		"email":     email,
		"is_active": true,
	})
	return count > 0, err
}

// Update user
func Update(id primitive.ObjectID, update bson.M) error {
	update["updated_at"] = time.Now()
	_, err := collection.UpdateOne(
		context.Background(),
		bson.M{"_id": id},
		bson.M{"$set": update},
	)
	return err
}

// UpdateBySupabaseID updates user by Supabase ID
func UpdateBySupabaseID(supabaseID string, update bson.M) error {
	update["updated_at"] = time.Now()
	_, err := collection.UpdateOne(
		context.Background(),
		bson.M{"supabase_user_id": supabaseID},
		bson.M{"$set": update},
	)
	return err
}

// Delete user (soft delete)
func Delete(id primitive.ObjectID) error {
	return Update(id, bson.M{"is_active": false})
}

// List users with filter
func List(filter bson.M, limit int64, offset int64) ([]*User, error) {
	if filter == nil {
		filter = bson.M{}
	}
	filter["is_active"] = true

	findOptions := options.Find()
	if limit > 0 {
		findOptions.SetLimit(limit)
	}
	if offset > 0 {
		findOptions.SetSkip(offset)
	}

	cursor, err := collection.Find(
		context.Background(),
		filter,
		findOptions,
	)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background())

	var users []*User
	if err := cursor.All(context.Background(), &users); err != nil {
		return nil, err
	}

	return users, nil
}

// Count users
func Count(filter bson.M) (int64, error) {
	if filter == nil {
		filter = bson.M{}
	}
	filter["is_active"] = true
	return collection.CountDocuments(context.Background(), filter)
}
