package delete_triggers

type Context struct {
	inventoryId string
}

func NewContext(inventoryId string) *Context {
	return &Context{
		inventoryId: inventoryId,
	}
}

func (c *Context) InventoryId() string {
	return c.inventoryId
}
