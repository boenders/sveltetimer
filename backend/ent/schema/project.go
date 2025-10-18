package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// Project holds the schema definition for the Project entity.
type Project struct {
	ent.Schema
}

// Fields of the Project.
func (Project) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New),
		field.String("name"),
		field.String("color"),
		field.String("icon"),
		field.Int("days_worked").Default(0).
			StructTag(`json:"daysWorked"`),
		field.Int("time_worked").Default(0).
			StructTag(`json:"timeWorked"`),
		field.Time("created_at").Default(time.Now).
			StructTag(`json:"-"`),
	}
}

// Edges of the Project.
func (Project) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("workitems", Workitem.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.From("owner", User.Type).
			Ref("projects").
			Unique().
			Required(),
	}
}
