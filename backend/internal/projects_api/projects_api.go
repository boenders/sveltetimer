package projectsapi

import (
	"context"
	"log"
	"regexp"
	"strings"

	"github.com/boeders/svelte-timer-backend/ent"
	"github.com/boeders/svelte-timer-backend/internal/utils"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

func New(r fiber.Router, repository projectRepository) projectsApi {
	projectsApi := projectsApi{repository}
	r.Get("/", projectsApi.getProjects)
	r.Post("/", projectsApi.createProject)
	r.Get("/:projectid", projectsApi.getProject)
	r.Patch("/:projectid", projectsApi.modifyProject)
	r.Delete("/:projectid", projectsApi.removeProject)
	return projectsApi
}

type projectsApi struct {
	repository projectRepository
}

func (p projectsApi) getProjects(c *fiber.Ctx) error {
	valid, err := utils.ValidateSession(c)
	if !valid {
		return err
	}

	userid := c.Params("userid")
	projects, err := p.repository.getProjects(c.Context(), userid)
	if err != nil {
		log.Println("Could not retrieve projects from database for user", c.Params("userid"), err)
		return err
	}
	return c.Status(200).JSON(projects)
}

func (p projectsApi) createProject(c *fiber.Ctx) error {
	valid, err := utils.ValidateSession(c)
	if !valid {
		return err
	}

	project := projectModel{}
	if err := c.BodyParser(&project); err != nil {
		log.Println("Could not parse project", project, err)
		return c.SendStatus(400)
	}

	// Validate name: not empty, not whitespace-only, and within length limit
	if len(project.Name) == 0 || len(strings.TrimSpace(project.Name)) == 0 || len(project.Name) > 128 {
		return c.SendStatus(400)
	}

	// Validate icon: not empty and within length limit
	if len(project.Icon) == 0 || len(project.Icon) > 32 {
		return c.SendStatus(400)
	}

	// Validate color format: must be exactly #RRGGBB
	colorValid, err := regexp.MatchString("^#[0-9a-fA-F]{6}$", project.Color)
	if err != nil || !colorValid {
		return c.SendStatus(400)
	}

	userid := c.Params("userid")
	project.Owner = userid
	projectEntity, err := p.repository.createProject(c.Context(), project)
	if err != nil {
		log.Println("Could not create new project", project, err)
		return c.SendStatus(400)
	}

	return c.Status(201).JSON(projectEntity)
}

func (p projectsApi) getProject(c *fiber.Ctx) error {
	valid, err := utils.ValidateSession(c)
	if !valid {
		return err
	}

	projectid, err := uuid.Parse(c.Params("projectid"))
	if err != nil {
		log.Println("Could not parse projectid to uuid", c.Params("projectid"), err)
		return err
	}
	project, err := p.repository.getProject(c.Context(), projectid)
	if err != nil {
		log.Println("Could not retrieve project by id", projectid, err)
		return err
	}
	return c.Status(200).JSON(project)
}

func (p projectsApi) modifyProject(c *fiber.Ctx) error {
	valid, err := utils.ValidateSession(c)
	if !valid {
		return err
	}

	userid := c.Params("userid")
	projectid, err := uuid.Parse(c.Params("projectid"))
	if err != nil {
		log.Println("Could not parse projectid to uuid", c.Params("projectid"), err)
		return err
	}
	project := projectModel{}
	if err := c.BodyParser(&project); err != nil {
		log.Println("Could not parse project", projectid, err)
		return err
	}

	project.ID = projectid
	project.Owner = userid
	log.Println("Current updated values")
	projectEntity, err := p.repository.modifyProject(c.Context(), project)
	if err != nil {
		log.Println("Could not modify project", project, err)
		return err
	}
	return c.Status(200).JSON(projectEntity)
}

func (p projectsApi) removeProject(c *fiber.Ctx) error {
	valid, err := utils.ValidateSession(c)
	if !valid {
		return err
	}

	projectid, err := uuid.Parse(c.Params("projectid"))
	if err != nil {
		log.Println("Could not parse projectid to uuid", c.Params("projectid"), err)
		return err
	}

	if err = p.repository.deleteProject(c.Context(), projectid); err != nil {
		log.Println("Could not delete project", projectid, err)
		return err
	}
	return c.SendStatus(200)
}

type projectModel struct {
	ID    uuid.UUID `json:"id,omitempty"`
	Name  string    `json:"name,omitempty"`
	Color string    `json:"color,omitempty"`
	Icon  string    `json:"icon,omitempty"`
	Owner string    `json:"owner,omitempty"`
}

type projectRepository interface {
	createProject(ctx context.Context, project projectModel) (*ent.Project, error)
	getProjects(ctx context.Context, userid string) ([]*ent.Project, error)
	getProject(ctx context.Context, projectid uuid.UUID) (*ent.Project, error)
	modifyProject(ctx context.Context, project projectModel) (*ent.Project, error)
	deleteProject(ctx context.Context, projectid uuid.UUID) error
}
