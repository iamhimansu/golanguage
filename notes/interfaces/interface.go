package interfaces

type Saver interface {
	Save() error
}

type Outputtable interface {
	Saver
	Display()
}
