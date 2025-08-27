package service

import "fmt"

// create the interface
type HasMarried interface {
	GetMarried()
}

// creating the struct that implements the interface
type Person struct {
	Name string
	IsMarried bool
}

// implements the interface by creating struct's method
func (person Person) PersonGetMarried() string {
	if person.IsMarried {
		return person.Name + " has been married."
	} else {
		return person.Name + " is not married yet."
	}
}

// implementing interface to another struct
type Teacher struct {
	Name, Nip string
	IsMarried bool
}

func (teacer Teacher) TeacherGetMarried() string {
	if teacer.IsMarried {
		return "That teacher with name " + teacer.Name + " has been married."
	} else {
		return "That teacher with name " + teacer.Name + " is not married yet."
	}
}

func RunInterface() {
	hamzan := Person{Name: "Hamzan Wahyudi", IsMarried: false}
	imam := Person{Name: "Imam Ikhalsul Jihad", IsMarried: true}

	fmt.Println(hamzan.PersonGetMarried())
	fmt.Println(imam.PersonGetMarried())

	englishTeacher := Teacher{Name: "Mr. Anjay", Nip: "12319238", IsMarried: false}
	artTeacher := Teacher{Name: "Mr. Artis", Nip: "1271823", IsMarried: true}

	fmt.Println(englishTeacher.TeacherGetMarried())
	fmt.Println(artTeacher.TeacherGetMarried())
}