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

type Result struct {
	Date     string
	Opponent string
	Score    string
	Goals    int
	Assists  int
	Grade    int
}

type FootPage struct {
	Login          string
	Err            error
	IndividualList []Result
	RecordGoals    int
	CountMathes    int
	CountMinutes   int
	CountGoals     int
	CountAssists   int
	GradeAVG       float64
}

type AddResult struct {
	Login string
	Err   error
	Res   Result
}

type GymPage struct {
	Login string
}

type Page struct {
	Login string
}
