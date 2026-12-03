package router

type AccessMode int

const (
	AccessPublic AccessMode = iota
	AccessOptional
	AccessAuth
)

// RouteSpec is the declarative route table. Routes in generatedSpecs are
// covered by the Java parity test; customSpecs contains post-migration routes
// that are registered alongside them.
type RouteSpec struct {
	Method       string
	Path         string
	OriginalPath string
	Authority    string
	Access       AccessMode
	Controller   string
	JavaClass    string
	JavaMethod   string
	HandlerKey   string
	Table        string
	Param        string
	Module       string
	Description  string
	OpLog        bool
	ParamLog     bool
	ResultLog    bool
}
