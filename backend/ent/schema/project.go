package schema

import (
  "time"

  "entgo.io/ent"
  "entgo.io/ent/schema/field"
  "entgo.io/ent/schema/edge"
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

    field.Time("created_at").Default(time.Now),
  }
}

// Edges of the Project.
func (Project) Edges() []ent.Edge {
  return []ent.Edge{
    edge.To("workitems", Workitem.Type).
      StorageKey(edge.Column("project")),
    edge.From("owner", User.Type).
      Ref("projects").
      Unique().
      Required(),
  }
}
