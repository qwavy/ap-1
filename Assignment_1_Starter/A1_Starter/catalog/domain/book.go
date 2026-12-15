package book

import "errors"

type Book struct {
	id       int
	title    string
	loanDays int
}

const MIN_LOAN_DAYS = 1
const MAX_LOAN_DAYS = 30

var (
	ErrInvalidLoanDays = errors.New("invalid loan days")
)

func NewBook(id int, title string, loanDays int) (*Book, error) {

	if loanDays < MIN_LOAN_DAYS && loanDays > MAX_LOAN_DAYS {
		return nil, ErrInvalidLoanDays
	}

	return &Book{
		id:       id,
		title:    title,
		loanDays: loanDays,
	}, nil
}

func (b *Book) ID() int {
	return b.id
}

func (b *Book) Title() string {
	return b.title
}

func (b *Book) LoanDays() int {
	return b.loanDays
}
