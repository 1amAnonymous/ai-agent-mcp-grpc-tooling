package memory

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type mongoMemoryRepository struct {
	conversations *mongo.Collection
	toolExecs     *mongo.Collection
}

func NewMongoMemoryRepository(db *mongo.Database) MemoryRepository {
	return &mongoMemoryRepository{
		conversations: db.Collection("agent_conversations"),
		toolExecs:     db.Collection("tool_executions"),
	}
}

func (r *mongoMemoryRepository) SaveConversation(ctx context.Context, record *ConversationRecord) error {
	record.ID = primitive.NewObjectID().Hex()
	record.CreatedAt = time.Now().Format(time.RFC3339)
	_, err := r.conversations.InsertOne(ctx, record)
	return err
}

func (r *mongoMemoryRepository) GetConversations(ctx context.Context, sessionID string, limit int) ([]*ConversationRecord, error) {
	opts := options.Find().SetSort(bson.M{"created_at": -1}).SetLimit(int64(limit))
	cursor, err := r.conversations.Find(ctx, bson.M{"session_id": sessionID}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var records []*ConversationRecord
	if err := cursor.All(ctx, &records); err != nil {
		return nil, err
	}
	for i, j := 0, len(records)-1; i < j; i, j = i+1, j-1 {
		records[i], records[j] = records[j], records[i]
	}
	return records, nil
}

func (r *mongoMemoryRepository) SaveToolExecution(ctx context.Context, record *ToolExecutionRecord) error {
	record.ID = primitive.NewObjectID().Hex()
	record.ExecutedAt = time.Now().Format(time.RFC3339)
	_, err := r.toolExecs.InsertOne(ctx, record)
	return err
}

func (r *mongoMemoryRepository) GetToolExecutions(ctx context.Context, sessionID string, limit int) ([]*ToolExecutionRecord, error) {
	opts := options.Find().SetSort(bson.M{"executed_at": -1}).SetLimit(int64(limit))
	cursor, err := r.toolExecs.Find(ctx, bson.M{"session_id": sessionID}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var records []*ToolExecutionRecord
	if err := cursor.All(ctx, &records); err != nil {
		return nil, err
	}
	for i, j := 0, len(records)-1; i < j; i, j = i+1, j-1 {
		records[i], records[j] = records[j], records[i]
	}
	return records, nil
}
