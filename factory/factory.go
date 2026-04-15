package factory

// if a group of closely related struct shares the same method , if we implement the factory pattern

//eg connecting to differenct DB

type DB struct {
	dbType       string
	dbConnection string
}

type MySQL struct {
	DB
}

type MongoDB struct {
	DB
}

type DatabaseMethods interface {
	Connect() string
}

func (m MySQL) Connect() string {
	return "MySQL connected"
}

func (m MongoDB) Connect() string {
	return "MongoDB connected"
}

// creation factory
// it return the different implementation of the methods defined in DatabaseMethods
func NewDB(dbType string) DatabaseMethods {
	switch dbType {
	case "mysql":
		return MySQL{
			DB: DB{
				dbType:       "sql",
				dbConnection: "test",
			},
		}
	case "mongo":
		return MongoDB{}
	default:
		return nil
	}
}

// usage
// db := NewDB("mongo")
// fmt.Println(db.Connect())
