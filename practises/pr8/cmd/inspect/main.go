package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/Dilvi/Mirea-TIP/practises/pr8/internal/db"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	c, e := db.Connect(ctx, os.Getenv("MONGO_URI"))
	if e != nil {
		log.Fatal("MongoDB unavailable")
	}
	defer c.Disconnect(context.Background())
	col := c.Database(os.Getenv("MONGO_DB")).Collection("notes")
	idx, e := col.Indexes().ListSpecifications(ctx)
	if e != nil {
		log.Fatal(e)
	}
	for _, i := range idx {
		fmt.Println("index:", i.Name, i.KeysDocument)
	}
	cur, e := col.Find(ctx, bson.M{})
	if e != nil {
		log.Fatal(e)
	}
	defer cur.Close(ctx)
	fmt.Println("db.notes.find({})")
	for cur.Next(ctx) {
		fmt.Println(cur.Current.String())
	}
	if e = cur.Err(); e != nil {
		log.Fatal(e)
	}
}
