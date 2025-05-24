package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// User holds the schema definition for the User entity.
type User struct {
	ent.Schema
}

// Fields of the User.
func (User) Fields() []ent.Field {
	return []ent.Field{
		field.String("id"),
		field.String("worktime"),
		field.String("breaktime"),
		field.Int("workdays"),
		field.Bool("anonymous_user").
			StructTag(`json:"anonymousUser,omitempty`),

		field.UUID("token_part", uuid.UUID{}).Optional().
			StructTag(`json:"tokenPart,omitempty"`),
		field.Time("created_at").Default(time.Now).
			StructTag(`json:"-"`),
	}
}

// Edges of the User.
func (User) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("projects", Project.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("current_project", Project.Type).
			Unique().
			StructTag(`json:"currentProject"`),
		edge.To("locations", Location.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("current_location", Location.Type).
			Unique().
			StructTag(`json:"currentLocation"`),
	}
}
