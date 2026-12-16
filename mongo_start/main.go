package main

import (
	"context"
	"fmt"
	"log"

	//"go.mongodb.org/mongo-driver/v2/mongo/beson"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

func main() {
	ctx := context.TODO()
	opts := options.Client().ApplyURI("mongodb://localhost:27017")
	// Get client to work to mongodb server
	client, err := mongo.Connect(opts)
	if err != nil {
		log.Fatal(err)
	}

	defer client.Disconnect(ctx) // close current connection

	fmt.Printf("%T\n", client)
	// Ping mongodb server
	if err := client.Ping(ctx, readpref.Primary()); err != nil {
		log.Fatal(err)
	}
	//Get all database names
	dbNames, err := client.ListDatabaseNames(ctx, bson.M{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(dbNames)

	// Create new datebase and new collection
	exampleDB := client.Database("exdb")

	fmt.Printf("%T\n", exampleDB)

	exampleCollection := exampleDB.Collection("example")
	fmt.Printf("%T\n", exampleCollection)
	//========
	//  Create
	//========
	newDoc := bson.D{{Key: "strEx", Value: "Hello, Mongo!"},
		{Key: "intEx", Value: 12},
		{Key: "strSlice", Value: []string{"first", "second", "third"}},
	}
	r, err := exampleCollection.InsertOne(ctx, newDoc)
	if err != nil {
		log.Fatal(err)
	}
	// Print new document "_id"
	fmt.Println("Create:")
	fmt.Println(r.InsertedID, r.Acknowledged)
	// Insert many documents
	newDocs := []any{
		bson.D{
			{Key: "strEx", Value: "Hello, Students!"},
			{Key: "intEx", Value: 12},
			{Key: "strSlice", Value: []string{"first2", "second2", "third2"}},
		},
		bson.D{
			{Key: "strEx", Value: "Hello, Teacher!"},
			{Key: "intEx", Value: 124},
			{Key: "strSlice", Value: []string{"first3", "second3", "third3"}},
		},
	}
	rs, err := exampleCollection.InsertMany(ctx, newDocs)
	if err != nil {
		log.Fatal(err)
	}
	// Print new documents "_id"s
	fmt.Println(rs.InsertedIDs)

	//========
	//  Read
	//========

	// find docement by ObjectID
	c := exampleCollection.FindOne(ctx, bson.M{"_id": r.InsertedID})
	var exampleResult bson.M
	err = c.Decode(&exampleResult)
	if err != nil {
		log.Fatal(err)
	}

	//Print docoment
	fmt.Printf("\nItem with ID: %v, containing the following:\n", exampleResult["_id"])
	fmt.Println("Key: strEx", exampleResult["strEx"])
	fmt.Println("Key: IntEx", exampleResult["intEx"])
	fmt.Println("Key: strSlice", exampleResult["strSlice"])

	// find document by vakue ObjectID
	objectID, err := bson.ObjectIDFromHex("6b202157c5991af808460479")
	err = c.Decode(&exampleResult)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(objectID)

	second_st := exampleCollection.FindOne(ctx, bson.M{"_id": bson.M{"$eq": objectID}})

	var secondResult bson.M
	err = second_st.Decode(&secondResult)
	if err != nil {
		log.Fatal(err)
	}

	//Print docoment
	fmt.Printf("\nItem with ID: %v, containing the following:\n", secondResult["_id"])
	fmt.Println("Key: strEx", secondResult["strEx"])
	fmt.Println("Key: IntEx", secondResult["intEx"])
	fmt.Println("Key: strSlice", secondResult["strSlice"])

	//Get all documents
	allExampls, err := exampleCollection.Find(ctx, bson.M{})
	if err != nil {
		log.Fatal(err)
	}

	var resExamples []bson.M

	if err := allExampls.All(ctx, &resExamples); err != nil {

		log.Fatal(err)
	}
	for _, e := range resExamples {
		fmt.Printf("\nItem with ID: %v, containing the following:\n", e["_id"])
		fmt.Println("Key: strEx", e["strEx"])
		fmt.Println("Key: IntEx", e["intEx"])
		fmt.Println("Key: strSlice", e["strSlice"])
	}

	//========
	//  Update
	//========

	//Update one document

	rUpd, err := exampleCollection.UpdateOne(
		ctx,
		bson.M{"_id": r.InsertedID},
		bson.D{
			{Key: "$set", Value: bson.M{"strEx": "Change string"}},
		},
	)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(rUpd.ModifiedCount)

	// Check new data
	srUpd := exampleCollection.FindOne(ctx, bson.M{"_id": r.InsertedID})

	var exampleUpd bson.M
	err = srUpd.Decode(&exampleUpd)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("\nItem with ID: %v, containing the following:\n", exampleUpd["_id"])
	fmt.Println("Key: strEx", exampleUpd["strEx"])

	//Update many documents
	manyUpd, err := exampleCollection.UpdateMany(ctx,
		bson.D{{Key: "intEx", Value: bson.D{{Key: "$gt", Value: 60}}}},
		bson.D{
			{Key: "$set", Value: bson.M{"intEx": 60}},
		},
	)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(manyUpd.ModifiedCount)

	// ==========
	//   Delete
	// ==========

	rDel, err := exampleCollection.DeleteOne(ctx, bson.M{"_id": r.InsertedID})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Count of deleted documents:", rDel.DeletedCount)

	// Delete full collection
	//defer exampleCollection.Drop(ctx)
}
