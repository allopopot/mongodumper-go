package operations

import (
	"context"
	"mongodumper-go/dbcontext"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func Introspect() map[string][]string {
	var ax = make(map[string][]string)
	databases, _ := dbcontext.DB.ListDatabaseNames(context.TODO(), bson.D{})
	for _, v := range databases {
		if v == "admin" || v == "local" {
			continue
		}
		collections, _ := dbcontext.DB.Database(v).ListCollectionNames(context.TODO(), bson.D{})
		ax[v] = collections
	}
	return ax
}
