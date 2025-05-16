package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// Workitem holds the schema definition for the Workitem entity.
type Location struct {
	ent.Schema
}

// Fields of the Workitem.
func (Location) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New),
		field.String("name"),
		field.String("icon"),
		field.String("color"),
		field.Bool("public"),

		field.Time("created_at").Default(time.Now).
			StructTag(`json:"-"`),
	}
}

// Edges of the Workitem.
func (Location) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("workitems", Workitem.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.From("owner", User.Type).
			Ref("locations").
			Required().
			Unique(),
	}
}
