package projectsapi

import (
	"context"

	"github.com/boeders/svelte-timer-backend/ent"
	"github.com/boeders/svelte-timer-backend/ent/project"
	"github.com/boeders/svelte-timer-backend/ent/user"
	"github.com/google/uuid"
)

func NewRepository(client *ent.Client) projectRepository {
	return projectRepositoryImpl{client}
}

type projectRepositoryImpl struct {
	entClient *ent.Client
}

func (r projectRepositoryImpl) createProject(project projectModel) (*ent.Project, error) {
	return r.entClient.Project.
		Create().
		SetName(project.Name).
		SetColor(project.Color).
		SetIcon(project.Icon).
		SetOwnerID(project.Owner).
		Save(context.Background())
}
func (r projectRepositoryImpl) getProjects(userid uuid.UUID) ([]*ent.Project, error) {
	return r.entClient.Project.Query().
		Where(project.HasOwnerWith(user.ID(userid))).
		All(context.Background())
}
func (r projectRepositoryImpl) getProject(projectid uuid.UUID) (*ent.Project, error) {
	return r.entClient.Project.Get(context.Background(), projectid)
}
func (r projectRepositoryImpl) modifyProject(project projectModel) (*ent.Project, error) {
	updateBuilder := r.entClient.Project.UpdateOneID(project.ID)
	if project.Name != "" {
		updateBuilder = updateBuilder.SetName(project.Name)
	}
	if project.Color != "" {
		updateBuilder = updateBuilder.SetColor(project.Color)
	}
	if project.Icon != "" {
		updateBuilder = updateBuilder.SetIcon(project.Icon)
	}
	return updateBuilder.Save(context.Background())
}
func (r projectRepositoryImpl) deleteProject(projectid uuid.UUID) error {
	return r.entClient.Project.DeleteOneID(projectid).Exec(context.Background())
}
