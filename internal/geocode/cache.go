package geocode

type PointCache interface {
	Get(query string) (Point, bool)
	Put(query string, point Point)
}
