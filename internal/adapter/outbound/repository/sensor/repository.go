package sensor

import "go-projects/envi-monitor/pkg"

type Repository interface {
	IInsertReading
	IListReadings
	IGetReading
	IDeleteReadings
}

type sensor struct {
	pkg pkg.Package
}

func New(pkg pkg.Package) Repository {
	return &sensor{pkg: pkg}
}
