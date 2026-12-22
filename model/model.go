package model

type SignErr struct {
	Login    string
	ErrLogin string
	ErrPass  string
	ErrUser  error
}

type RegErr struct {
	Login    string
	ErrLogin string
	ErrPass  string
	ErrUser  error
}
