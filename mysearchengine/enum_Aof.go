package mysearchengine

type AofOp string

const (
	OpSet    AofOp = "SET"
	OpDelete AofOp = "DELETE"
)

type AofEntry struct {
	Op  AofOp
	Doc Document
}
