package operations

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mongodumper-go/dbcontext"
	"os"
	"path/filepath"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const restoreBatchSize = 1000

const duplicateKeyErrorCode = 11000

func RestoreCollection(filePath string, database string, collection string, onProgress func(rc int, tc int)) {
	file, err := os.Open(filepath.Join(filePath))
	if err != nil {
		panic(err)
	}
	defer file.Close()

	total, err := countJSONDocuments(file)
	if err != nil {
		panic(fmt.Errorf("reading %s: %w", filePath, err))
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		panic(fmt.Errorf("reading %s: %w", filePath, err))
	}
	onProgress(0, total)

	decoder := json.NewDecoder(bufio.NewReaderSize(file, 1<<20))

	tok, err := decoder.Token()
	if err != nil {
		panic(fmt.Errorf("reading %s: %w", filePath, err))
	}
	if delim, ok := tok.(json.Delim); !ok || delim != '[' {
		panic(fmt.Errorf("%s: expected JSON array, got %v", filePath, tok))
	}

	coll := dbcontext.DB.Database(database).Collection(collection)
	insertOpts := options.InsertMany().SetOrdered(false)

	batch := make([]any, 0, restoreBatchSize)
	count := 0

	flush := func() {
		if len(batch) == 0 {
			return
		}
		if _, err := coll.InsertMany(context.TODO(), batch, insertOpts); err != nil && !onlyDuplicateKeyErrors(err) {
			panic(fmt.Errorf("inserting into %s.%s: %w", database, collection, err))
		}
		count += len(batch)
		batch = batch[:0]
		onProgress(count, total)
	}

	for decoder.More() {
		var raw json.RawMessage
		if err := decoder.Decode(&raw); err != nil {
			panic(fmt.Errorf("decoding %s: %w", filePath, err))
		}

		var doc bson.Raw
		if err := bson.UnmarshalExtJSON(raw, true, &doc); err != nil {
			panic(fmt.Errorf("parsing document in %s: %w", filePath, err))
		}

		batch = append(batch, doc)
		if len(batch) == restoreBatchSize {
			flush()
		}
	}
	flush()

	if _, err := decoder.Token(); err != nil {
		panic(fmt.Errorf("reading end of %s: %w", filePath, err))
	}
}

func countJSONDocuments(file *os.File) (int, error) {
	decoder := json.NewDecoder(bufio.NewReaderSize(file, 1<<20))

	tok, err := decoder.Token()
	if err != nil {
		return 0, err
	}
	if delim, ok := tok.(json.Delim); !ok || delim != '[' {
		return 0, fmt.Errorf("expected JSON array, got %v", tok)
	}

	count := 0
	for decoder.More() {
		var raw json.RawMessage
		if err := decoder.Decode(&raw); err != nil {
			return 0, err
		}
		count++
	}

	if _, err := decoder.Token(); err != nil {
		return 0, err
	}
	return count, nil
}

func onlyDuplicateKeyErrors(err error) bool {
	var bwe mongo.BulkWriteException
	if !errors.As(err, &bwe) {
		var bwePtr *mongo.BulkWriteException
		if !errors.As(err, &bwePtr) || bwePtr == nil {
			return false
		}
		bwe = *bwePtr
	}
	if bwe.WriteConcernError != nil || len(bwe.WriteErrors) == 0 {
		return false
	}
	for _, we := range bwe.WriteErrors {
		if we.Code != duplicateKeyErrorCode {
			return false
		}
	}
	return true
}
