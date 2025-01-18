package workitemsapi

import "github.com/gofiber/fiber/v2"

func New(r fiber.Router) workItemsApi {
  workItemsApi := workItemsApi{}
  r.Get("/", workItemsApi.getWorkItems)
  r.Post("/", workItemsApi.createWorkItem)
  r.Get("/", workItemsApi.getWorkItem)
  r.Patch("/", workItemsApi.modifyWorkItem)
  r.Delete("/", workItemsApi.removeWorkItem)
  return workItemsApi
}

type workItemsApi struct { }

func (workItemsApi) getWorkItems(c *fiber.Ctx) error {
  return c.SendString("No workitems found")
}
func (workItemsApi) createWorkItem(c *fiber.Ctx) error {
  return c.SendString("No workitems found")
}
func (workItemsApi) getWorkItem(c *fiber.Ctx) error {
  return c.SendString("No workitems found")
}
func (workItemsApi) modifyWorkItem(c *fiber.Ctx) error {
  return c.SendString("No workitems found")
}
func (workItemsApi) removeWorkItem(c *fiber.Ctx) error {
  return c.SendString("No workitems found")
}
