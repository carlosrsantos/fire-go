package explorer

import (
	"math"
	"time"

	"cloud.google.com/go/firestore"
	"google.golang.org/genproto/googleapis/type/latlng"
	"google.golang.org/protobuf/encoding/protowire"
)

const MaxCommitRequestBytes = 18 << 20

// CommitBaseSize conta o campo database de CommitRequest.
func CommitBaseSize(database string) int { return wireBytes(1, len(database)) }

// CommitCreateSize calcula o tamanho da entrada writes com update e exists=false.
// Os números de campo correspondem ao protocolo Firestore v1. O teste compara
// este cálculo com proto.Size para os valores do codec.
func CommitCreateSize(document string, fields map[string]any) int {
	doc := wireBytes(1, len(document)) + wireFields(2, fields)
	precondition := wireVarint(1, 0)
	return wireBytes(2, wireBytes(1, doc)+wireBytes(4, precondition))
}

func wireBytes(field protowire.Number, size int) int {
	return protowire.SizeTag(field) + protowire.SizeBytes(size)
}

func wireVarint(field protowire.Number, value uint64) int {
	return protowire.SizeTag(field) + protowire.SizeVarint(value)
}

func wireFixed64(field protowire.Number) int { return protowire.SizeTag(field) + 8 }

func wireFields(field protowire.Number, fields map[string]any) int {
	size := 0
	for key, value := range fields {
		size += wireBytes(field, wireBytes(1, len(key))+wireBytes(2, wireValue(value)))
	}
	return size
}

func wireValue(value any) int {
	switch v := value.(type) {
	case nil:
		return wireVarint(11, 0)
	case bool:
		return wireVarint(1, 0)
	case int64:
		return wireVarint(2, uint64(v))
	case float64:
		return wireFixed64(3)
	case string:
		return wireBytes(17, len(v))
	case []byte:
		return wireBytes(18, len(v))
	case *firestore.DocumentRef:
		return wireBytes(5, len(v.Path))
	case map[string]any:
		return wireBytes(6, wireFields(1, v))
	case []any:
		size := 0
		for _, item := range v {
			size += wireBytes(1, wireValue(item))
		}
		return wireBytes(9, size)
	case time.Time:
		size := 0
		if seconds := v.Unix(); seconds != 0 {
			size += wireVarint(1, uint64(seconds))
		}
		if nanos := v.Nanosecond(); nanos != 0 {
			size += wireVarint(2, uint64(nanos))
		}
		return wireBytes(10, size)
	case *latlng.LatLng:
		size := 0
		if math.Float64bits(v.Latitude) != 0 {
			size += wireFixed64(1)
		}
		if math.Float64bits(v.Longitude) != 0 {
			size += wireFixed64(2)
		}
		return wireBytes(8, size)
	default:
		panic("tipo não convertido pelo codec FireGo")
	}
}
