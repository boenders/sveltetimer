package projectsapi

import "github.com/gofiber/fiber/v2"

func New(r fiber.Router) projectsApi {
  projectsApi := projectsApi{}
  r.Get("/", projectsApi.getProjects)
  r.Post("/", projectsApi.createProject)
  r.Get("/:projectid", projectsApi.getProject)
  r.Patch("/:projectid", projectsApi.modifyProject)
  r.Delete("/:projectid", projectsApi.removeProject)
  return projectsApi
}


type projectsApi struct { }

func (projectsApi) getProjects(c *fiber.Ctx) error {
  return c.SendString("No project found")
}

func (projectsApi) createProject(c *fiber.Ctx) error {
  return c.SendString("No project found")
}

func (projectsApi) getProject(c *fiber.Ctx) error {
  return c.SendString("No project found")
}

func (projectsApi) modifyProject(c *fiber.Ctx) error {
  return c.SendString("No project found")
}

func (projectsApi) removeProject(c *fiber.Ctx) error {
  return c.SendString("No project found")
}

