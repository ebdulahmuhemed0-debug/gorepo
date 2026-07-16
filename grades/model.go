package grades

type Grade struct {
	ID        int     
	StudentID int     
	Subject   string 
	Score     float64 
}

var GradesDB = []Grade{}
var CurrentID = 1