package scalar

import (
	"fmt"
	"github.com/99designs/gqlgen/graphql"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"io"
)

func MarshalObjectID(id primitive.ObjectID) graphql.Marshaler {
	return graphql.WriterFunc(func(w io.Writer) {
		io.WriteString(w, `"`+id.Hex()+`"`)
	})
}

func UnmarshalObjectID(v interface{}) (primitive.ObjectID, error) {
	str, ok := v.(string)
	if !ok {
		return primitive.ObjectID{}, fmt.Errorf("ids must be strings")
	}
	return primitive.ObjectIDFromHex(str)
}
