package commands

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"app/models"
	"app/services"
)

// ImportMongo copies decks and deck versions from the legacy MongoDB database.
type ImportMongo struct {
	uri      string
	database string
}

type mongoDeck struct {
	ID          bson.ObjectID `bson:"_id"`
	Name        string        `bson:"name"`
	Format      string        `bson:"format"`
	Description string        `bson:"description"`
}

type mongoDeckVersion struct {
	DeckID      bson.ObjectID `bson:"deck_id"`
	Version     int64         `bson:"version"`
	Description string        `bson:"description"`
}

func (*ImportMongo) Name() string { return "mongo:import" }
func (*ImportMongo) Description() string {
	return "Import decks and deck versions from the legacy MongoDB database"
}

func (i *ImportMongo) Flags(flags *flag.FlagSet) {
	flags.StringVar(&i.uri, "uri", "", "MongoDB connection `uri` (defaults to MONGO_URI)")
	flags.StringVar(&i.database, "database", "mtg_decklogger", "MongoDB `database` to read from")
}

func (i *ImportMongo) Run(ctx context.Context, c *console.Console) error {
	uri := i.uri
	if uri == "" {
		uri = services.From(ctx).MongoURI
	}
	if uri == "" {
		return errors.New("no MongoDB URI: pass --uri or set MONGO_URI")
	}

	existing, err := model.Query[models.Deck]().Count(ctx)
	if err != nil {
		return err
	}
	if existing > 0 {
		return fmt.Errorf("the decks table already has %d rows; refusing to import twice", existing)
	}

	decks, versions, err := i.read(ctx, uri)
	if err != nil {
		return err
	}

	var importedVersions, orphans int
	err = db.Transaction(ctx, func(ctx context.Context) error {
		ids := make(map[bson.ObjectID]int64, len(decks))
		for _, doc := range decks {
			deck := models.Deck{Name: doc.Name, Format: doc.Format, Description: nullable(doc.Description)}
			if err := model.Create(ctx, &deck); err != nil {
				return fmt.Errorf("import deck %s: %w", doc.ID.Hex(), err)
			}
			ids[doc.ID] = deck.ID
		}

		for _, doc := range versions {
			deckID, ok := ids[doc.DeckID]
			if !ok {
				orphans++
				continue
			}

			version := models.DeckVersion{DeckID: deckID, Version: doc.Version, Description: nullable(doc.Description)}
			if err := model.Create(ctx, &version); err != nil {
				return fmt.Errorf("import version %d of deck %s: %w", doc.Version, doc.DeckID.Hex(), err)
			}
			importedVersions++
		}

		return nil
	})
	if err != nil {
		return err
	}

	if orphans > 0 {
		c.Warnf("Skipped %d versions whose deck no longer exists.", orphans)
	}
	c.Successf("Imported %d decks and %d deck versions.", len(decks), importedVersions)

	return nil
}

func (i *ImportMongo) read(ctx context.Context, uri string) ([]mongoDeck, []mongoDeckVersion, error) {
	client, err := mongo.Connect(options.Client().ApplyURI(uri).SetTimeout(10 * time.Second))
	if err != nil {
		return nil, nil, fmt.Errorf("connect to MongoDB: %w", err)
	}
	defer client.Disconnect(context.WithoutCancel(ctx))

	database := client.Database(i.database)

	var decks []mongoDeck
	if err := findAll(ctx, database.Collection("decks"), &decks); err != nil {
		return nil, nil, fmt.Errorf("read decks: %w", err)
	}

	var versions []mongoDeckVersion
	if err := findAll(ctx, database.Collection("deck_versions"), &versions); err != nil {
		return nil, nil, fmt.Errorf("read deck versions: %w", err)
	}

	return decks, versions, nil
}

func findAll[T any](ctx context.Context, collection *mongo.Collection, into *[]T) error {
	cursor, err := collection.Find(ctx, bson.D{}, options.Find().SetSort(bson.D{{Key: "_id", Value: 1}}))
	if err != nil {
		return err
	}

	return cursor.All(ctx, into)
}

func nullable(s string) *string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}

	return &s
}
