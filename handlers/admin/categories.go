package admin

import (
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type CategoryForm struct {
	Name      string `json:"name"`
	Slug      string `json:"slug" transform:"lowercase"`
	SortOrder int    `json:"sort_order"`
}

func (f *CategoryForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Slug, rule.Required, rule.AlphaDash, rule.Max(255)),
		rule.Field(&f.SortOrder, rule.Min(0)),
	)
}

func CategoriesIndex(r *web.Request) *web.Response {
	categories, err := model.Query[models.Category]().OrderBy("sort_order").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Categories/Index", inertia.Props{"categories": categories})
}

func CategoriesStore(r *web.Request) *web.Response {
	form, err := r.Validate[CategoryForm]()
	if err != nil {
		return web.Fail(err)
	}

	if taken, err := categoryTaken(r, form, 0); err != nil {
		return web.Fail(err)
	} else if taken {
		return web.Invalid("name", "Ya existe una categoría con ese nombre o slug.")
	}

	category := models.Category{Name: form.Name, Slug: form.Slug, SortOrder: form.SortOrder}
	if err := model.Create(r, &category); err != nil {
		return web.Fail(err)
	}

	if err := audit(r, "category.created", "category", category.ID, map[string]any{"slug": category.Slug}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("admin.categories.index")
}

func CategoriesUpdate(r *web.Request) *web.Response {
	category, err := model.FromRoute[models.Category](r, "category")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[CategoryForm]()
	if err != nil {
		return web.Fail(err)
	}

	if taken, err := categoryTaken(r, form, category.ID); err != nil {
		return web.Fail(err)
	} else if taken {
		return web.Invalid("name", "Ya existe una categoría con ese nombre o slug.")
	}

	if err := model.Update(r, &category, db.Values{
		"name":       form.Name,
		"slug":       form.Slug,
		"sort_order": form.SortOrder,
	}); err != nil {
		return web.Fail(err)
	}

	if err := audit(r, "category.updated", "category", category.ID, map[string]any{"slug": category.Slug}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("admin.categories.index")
}

func CategoriesDestroy(r *web.Request) *web.Response {
	category, err := model.FromRoute[models.Category](r, "category")
	if err != nil {
		return web.Fail(err)
	}

	inUse, err := model.Query[models.Benefit]().WhereEq("category_id", category.ID).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	if inUse > 0 {
		return web.Abort(http.StatusConflict)
	}

	if err := model.Delete(r, &category); err != nil {
		return web.Fail(err)
	}

	if err := audit(r, "category.deleted", "category", category.ID, nil); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("admin.categories.index")
}

func categoryTaken(r *web.Request, form CategoryForm, exceptID int64) (bool, error) {
	nameQuery := model.Query[models.Category]().WhereEq("name", form.Name)
	slugQuery := model.Query[models.Category]().WhereEq("slug", form.Slug)
	if exceptID > 0 {
		nameQuery = nameQuery.Where("id", "<>", exceptID)
		slugQuery = slugQuery.Where("id", "<>", exceptID)
	}

	nameCount, err := nameQuery.Count(r)
	if err != nil {
		return false, err
	}
	if nameCount > 0 {
		return true, nil
	}

	slugCount, err := slugQuery.Count(r)
	if err != nil {
		return false, err
	}

	return slugCount > 0, nil
}
