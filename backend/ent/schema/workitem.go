package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// Workitem holds the schema definition for the Workitem entity.
type Workitem struct {
	ent.Schema
}

// Fields of the Workitem.
func (Workitem) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New),
		field.String("day"),
		field.Int("start_time").
			StructTag(`json:"startTime,omitempty"`),
		field.Int("end_time").
			Optional().
			StructTag(`json:"endTime,omitempty"`),
		field.Enum("itemtype").
			Values("work", "break"),
		field.Time("created_at").Default(time.Now).
			StructTag(`json:"-"`),
		field.UUID("project_id", uuid.UUID{}).
			StructTag(`json:"projectId,omitempty"`),
		field.UUID("location_id", uuid.UUID{}).
			StructTag(`json:"locationId,omitempty"`),
	}
}

// Edges of the Workitem.
func (Workitem) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("project", Project.Type).
			Field("project_id").
			Ref("workitems").
			Unique().
			Required(),
		edge.From("location", Location.Type).
			Field("location_id").
			Ref("workitems").
			Unique().
			Required(),
	}
}
