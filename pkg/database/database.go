package database

var connection string

func init() { //package initialization (this func automatically running when this pkg imported)
	connection = "MySQL"
}

func GetDatabase() string {
	return connection
}