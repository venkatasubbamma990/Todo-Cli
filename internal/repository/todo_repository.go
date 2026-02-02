package repository

import (
	"context"
	"time"

	"github.com/todo-crud-cli/internal/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

const (
	todoCollection = "todos"
	dbTimeout      = 10 * time.Second
)

// TodoRepository handles MongoDB operations for todos.
type TodoRepository struct {
	col *mongo.Collection
}

// NewTodoRepository returns a new TodoRepository.
func NewTodoRepository(db *mongo.Database) *TodoRepository {
	return &TodoRepository{col: db.Collection(todoCollection)}
}

// Create inserts a new todo and returns it with ID.
func (r *TodoRepository) Create(ctx context.Context, todo *model.Todo) error {
	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()

	now := time.Now()
	todo.CreatedAt = now
	todo.UpdatedAt = now

	res, err := r.col.InsertOne(ctx, todo)
	if err != nil {
		return err
	}
	todo.ID = res.InsertedID.(primitive.ObjectID)
	return nil
}

// FindByID returns a todo by ID or nil if not found.
func (r *TodoRepository) FindByID(ctx context.Context, id primitive.ObjectID) (*model.Todo, error) {
	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()

	var todo model.Todo
	err := r.col.FindOne(ctx, bson.M{"_id": id}).Decode(&todo)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &todo, nil
}

// FindAll returns all todos, optionally filtered by completed status.
func (r *TodoRepository) FindAll(ctx context.Context, completed *bool) ([]*model.Todo, error) {
	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()

	filter := bson.M{}
	if completed != nil {
		filter["completed"] = *completed
	}

	cur, err := r.col.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	var todos []*model.Todo
	if err := cur.All(ctx, &todos); err != nil {
		return nil, err
	}
	return todos, nil
}

// Update updates a todo by ID. Only non-nil fields in input are updated.
func (r *TodoRepository) Update(ctx context.Context, id primitive.ObjectID, input *model.UpdateTodoInput) (*model.Todo, error) {
	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()

	set := bson.M{"updated_at": time.Now()}
	if input.Title != nil {
		set["title"] = *input.Title
	}
	if input.Description != nil {
		set["description"] = *input.Description
	}
	if input.Completed != nil {
		set["completed"] = *input.Completed
	}

	_, err := r.col.UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$set": set})
	if err != nil {
		return nil, err
	}
	return r.FindByID(ctx, id)
}

// Delete removes a todo by ID. Returns true if a document was deleted.
func (r *TodoRepository) Delete(ctx context.Context, id primitive.ObjectID) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, dbTimeout)
	defer cancel()

	res, err := r.col.DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		return false, err
	}
	return res.DeletedCount > 0, nil
}
