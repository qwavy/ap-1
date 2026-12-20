package catalog

type Book struct {
	ID       int
	Title    string
	LoanDays int
}

type Finder interface {
	Lookup(id int) (Book, bool)
}

type Catalog struct {
	books []Book
	index map[int]int
}

func (c *Catalog) Add(id int, title string) bool {
	if id < 0 || title == "" {
		return false
	}
	if _, exists := c.index[id]; exists {
		return false
	}
	if c.index == nil {
		c.index = make(map[int]int)
	}
	c.index[id] = len(c.books)
	c.books = append(c.books, Book{ID: id, Title: title})
	return true
}

func (c *Catalog) Lookup(id int) (Book, bool) {
	pos, ok := c.index[id]
	if !ok {
		return Book{}, false
	}
	return c.books[pos], true
}

func (c *Catalog) Books() []Book {
	result := make([]Book, len(c.books))
	copy(result, c.books)
	return result
}

func ValidPeriod(days int) bool {
	return false
}

func (c *Catalog) Borrow(id, days int) string {
	return ""
}

func (c *Catalog) Return(id int) string {
	return ""
}
