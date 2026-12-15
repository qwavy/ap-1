package catalog

import "fmt"

type Finder interface {
	Lookup(id int) (Book, bool)
}

func (c *Catalog) Add(id int, title string) bool {
	_, ok := c.index[id]
	if ok {
		return false
	}

	if id < 0 || id > 30 {
		fmt.Errorf("invalid ID")
		return false
	}

	if title == "" {
		fmt.Errorf("invalid title")
		return false
	}

	c.index[id] = Book{}

	// TODO: validate the record and add it once.
	return false
}

func (c *Catalog) Lookup(id int) (Book, bool) {
	// TODO: find the ID using your index.
	return Book{}, false
}

func (c *Catalog) Books() []Book {
	// TODO: return an independent copy in arrival order.
	return nil
}

func ValidPeriod(days int) bool {
	// TODO: check both limits.
	return false
}

func (c *Catalog) Borrow(id, days int) string {
	// TODO: check errors in the order given in the brief.
	return ""
}

func (c *Catalog) Return(id int) string {
	// TODO: update the book only on a successful return.
	return ""
}
