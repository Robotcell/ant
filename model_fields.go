package ant

import (
	"fmt"

	"github.com/skudra-go/ant/internal/meta"
	"github.com/skudra-go/ant/qb"
)

// Fields returns a probe for T. A probe holds no data. Its field addresses
// identify columns, so &Users.Age names the age column of User:
//
//	var Users = ant.Fields[User]()
//
// A field pointer into the value of an ant.JSON column, as
// &Users.Meta.V.Address.City, names the value at its json keys inside the
// document, which conditions, ordering and projections read as its Go type.
//
// Declare one probe per model at package level. By convention it is named after
// the model in the plural, as its table is, so the names never clash. Any name
// works.
func Fields[T any]() *T {
	return meta.Probe[T]()
}

// columnExpr resolves a probe field to its column as a shared expression, and
// its metadata. A field inside a JSON column's value resolves to the value, as
// readFieldOf's do.
func columnExpr[V any](field *V) (qb.Expr, *meta.Field, *meta.Model, error) {
	f, model, err := readFieldOf(field)
	if err != nil {
		return nil, nil, nil, err
	}

	return model.ColumnOf(f), f, model, nil
}

// fieldOf resolves a probe field to its metadata. A field inside a JSON
// column's value is refused: what takes a field from here writes, configures
// or names the column, which a value inside it is not.
func fieldOf[V any](field *V) (*meta.Field, *meta.Model, error) {
	f, model, err := readFieldOf(field)
	if err != nil {
		return nil, nil, err
	}

	if err := notJSONPath(f, model); err != nil {
		return nil, nil, err
	}

	return f, model, nil
}

// notJSONPath refuses f if it is a value inside a JSON column, naming it.
func notJSONPath(f *meta.Field, model *meta.Model) error {
	if f.JSONPath == nil {
		return nil
	}

	return fmt.Errorf(
		"%w: %s.%s is read and compared, not written, configured or named as a column",
		ErrJSONPath,
		model.Type.Name(),
		f.Name,
	)
}

// valueOf is readFieldOf for a field compared with a value, ordered or read
// into Go: a struct, map or slice inside a JSON column is neither, so it is
// refused, naming what works on it.
func valueOf[V any](field *V) (*meta.Field, *meta.Model, error) {
	f, model, err := readFieldOf(field)
	if err == nil && f.JSONPath != nil && f.JSONPath.As == qb.JSONDocument {
		err = fmt.Errorf(
			"%w: %s.%s holds a JSON object or array: compare the fields inside it, or use JSONContains, JSONHasKey, JSONLength or IsNull",
			ErrJSONPath,
			model.Type.Name(),
			f.Name,
		)
	}

	return f, model, err
}

// readFieldOf resolves a probe field to its metadata, for a read: a field
// inside a JSON column's value resolves to that value, whose ColumnOf reads it
// (decision 217).
func readFieldOf[V any](field *V) (*meta.Field, *meta.Model, error) {
	ref, ok := meta.Resolve(field)

	switch {
	case !ok:
		return nil, nil, ErrNotProbe
	case ref.Err != nil:
		return nil, nil, fmt.Errorf("%w: %s.%w", ErrJSONPath, ref.Model.Type.Name(), ref.Err)
	case ref.Field == nil:
		// The model and relation are here even though the field is not, so the
		// error names what it is: User.Posts, not just "a relation".
		return nil, nil, fmt.Errorf(
			"%w: %s.%s",
			ErrNotColumn,
			ref.Model.Type.Name(),
			ref.Relation.Name,
		)
	}

	return ref.Field, ref.Model, nil
}

// relation resolves a probe relation field.
func relation[V any](field *V) (*meta.Relation, error) {
	ref, ok := meta.Resolve(field)

	switch {
	case !ok:
		return nil, ErrNotProbe
	case ref.Relation == nil && ref.Field == nil:
		return nil, ErrNotRelation
	case ref.Relation == nil:
		// A column used as a relation names itself, as User.Name.
		return nil, fmt.Errorf("%w: %s.%s", ErrNotRelation, ref.Model.Type.Name(), ref.Field.Name)
	}

	return ref.Relation, nil
}

// wrongRelation is the error for a relation used with a model that does not own
// it. It names the relation, as Post.User, and the model it was used with.
func wrongRelation(r *meta.Relation, with *meta.Model) error {
	return fmt.Errorf(
		"%w: %s.%s is not a relation of %s",
		ErrWrongModel,
		r.Owner.Type.Name(),
		r.Name,
		with.Type.Name(),
	)
}

// wrongField is the error for a field used with a model it does not belong to.
// It names the field, as Post.Rank, and the model it was used with.
func wrongField(f *meta.Field, owner, with *meta.Model) error {
	return fmt.Errorf(
		"%w: %s.%s is not a field of %s",
		ErrWrongModel,
		owner.Type.Name(),
		f.Name,
		with.Type.Name(),
	)
}

// linkOf resolves a relation to R.
func linkOf[R any, V any](field *V) (*meta.Relation, meta.Link, error) {
	r, err := relation(field)
	if err != nil {
		return nil, meta.Link{}, err
	}

	link, err := linkFor(r)

	return r, link, err
}

// linkFor resolves a relation after configuring the models it connects.
func linkFor(r *meta.Relation) (meta.Link, error) {
	configureModel(r.Owner)
	configureModel(meta.OfType(r.Target))

	return r.Link()
}
