package students

type Student struct {
	ID    int   
	Name  string 
	Age   int    
	Grade string 
}

var StudentsDB = []Student{}
var CurrentID = 1