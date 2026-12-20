package notes

import (
	"context"
	"regexp"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type Repo struct{ col *mongo.Collection }

func Open(ctx context.Context, d *mongo.Database) (*Repo, error) {
	col := d.Collection("notes")
	_, e := col.Indexes().CreateOne(ctx, mongo.IndexModel{Keys: bson.D{{Key: "title", Value: 1}}, Options: options.Index().SetUnique(true)})
	return &Repo{col}, e
}
func (r *Repo) List(ctx context.Context, q, after string, limit, skip int64) ([]Note, error) {
	filter := bson.M{}
	if q != "" {
		filter["title"] = bson.Regex{Pattern: regexp.QuoteMeta(q), Options: "i"}
	}
	if after != "" {
		id, e := bson.ObjectIDFromHex(after)
		if e != nil {
			return nil, e
		}
		filter["_id"] = bson.M{"$lt": id}
	}
	cursor, e := r.col.Find(ctx, filter, options.Find().SetSort(bson.D{{Key: "_id", Value: -1}}).SetLimit(limit).SetSkip(skip))
	if e != nil {
		return nil, e
	}
	defer cursor.Close(ctx)
	out := []Note{}
	e = cursor.All(ctx, &out)
	return out, e
}
func (r *Repo) Stats(ctx context.Context) (bson.M, error) {
	cur, e := r.col.Aggregate(ctx, bson.A{bson.M{"$group": bson.M{"_id": nil, "count": bson.M{"$sum": 1}, "averageLength": bson.M{"$avg": bson.M{"$strLenCP": "$content"}}}}})
	if e != nil {
		return nil, e
	}
	defer cur.Close(ctx)
	item := bson.M{"count": 0, "averageLength": 0}
	if cur.Next(ctx) {
		if e = cur.Decode(&item); e != nil {
			return nil, e
		}
		delete(item, "_id")
	}
	return item, cur.Err()
}
func (r *Repo) Update(ctx context.Context, id bson.ObjectID, changes bson.M) (Note, error) {
	changes["updatedAt"] = time.Now().UTC().Truncate(time.Millisecond)
	var n Note
	e := r.col.FindOneAndUpdate(ctx, bson.M{"_id": id}, bson.M{"$set": changes}, options.FindOneAndUpdate().SetReturnDocument(options.After)).Decode(&n)
	return n, e
}
func (r *Repo) Delete(ctx context.Context, id bson.ObjectID) error {
	res, e := r.col.DeleteOne(ctx, bson.M{"_id": id})
	if e == nil && res.DeletedCount == 0 {
		return mongo.ErrNoDocuments
	}
	return e
}
func (r *Repo) Create(ctx context.Context, title, content string) (Note, error) {
	now := time.Now().UTC().Truncate(time.Millisecond)
	n := Note{bson.NewObjectID(), title, content, now, now}
	_, e := r.col.InsertOne(ctx, n)
	return n, e
}
func (r *Repo) ByID(ctx context.Context, id bson.ObjectID) (Note, error) {
	var n Note
	e := r.col.FindOne(ctx, bson.M{"_id": id}).Decode(&n)
	return n, e
}
