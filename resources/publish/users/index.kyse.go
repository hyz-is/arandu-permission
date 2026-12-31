//go:build kyse

package users

import (
	"html/template"
	"net/url"
	"strconv"
	"strings"

	"github.com/arandu-io/hesape/pagination"
	"github.com/arandu-io/kyse/components"
	permission "github.com/hyz-is/arandu-permission"
)

@go
// IndexData is what the handler hands this page.
type IndexData = permission.MembersPageData

func groupOptions(groups []permission.GroupRef) []components.SelectOption {
	options := make([]components.SelectOption, 0, len(groups))
	for _, group := range groups {
		options = append(options, components.SelectOption{Value: group.Slug, Label: group.Name})
	}
	return options
}

// personCell names one person and leads to their screen: the name with the
// e-mail under it, or the identifier when the application named nobody.
func personCell(data IndexData, userID string) template.HTML {
	class := "font-mono text-xs"
	if data.People.Named(userID) {
		class = ""
	}
	link := components.Link(components.LinkProps{
		Label: data.People.Label(userID),
		URL: data.Prefix + "/users/" + userID,
		Variant: "hover",
		// The identifying cell leads to the person, and a script that
		// follows data-row-link makes the whole row do the same.
		ComponentProps: components.ComponentProps{Class: class, Attrs: components.Attrs{"data-row-link": ""}},
	})
	detail := data.People.Detail(userID)
	if detail == "" {
		return link
	}
	// One block, because on a narrow screen the table lays the children of a
	// cell side by side.
	return `<div class="flex min-w-0 flex-col items-start">` + link +
		template.HTML(`<span class="text-muted-foreground text-xs">` + template.HTMLEscapeString(detail) + `</span></div>`)
}

// personColumn is what the first column holds: people once the application
// names them, and identifiers until then.
func personColumn(data IndexData) string {
	if len(data.People) > 0 {
		return data.Labels.T("noun.person_one")
	}
	return data.Labels.T("field.identifier")
}

func membersTable(data IndexData) components.DataTableProps {
	rows := make([]components.TableRow, 0, len(data.Members))
	for _, person := range data.Members {
		links := make([]string, 0, len(person.Groups))
		for _, group := range person.Groups {
			links = append(links, string(components.Link(components.LinkProps{
				Label: group.Slug,
				URL: data.Prefix + "/groups/" + group.ID,
				Variant: "hover",
			})))
		}
		cells := []components.TableCell{
			{HTML: personCell(data, person.UserID)},
		}
		if len(links) > 0 {
			cells = append(cells, components.TableCell{HTML: template.HTML(strings.Join(links, " · "))})
		} else {
			cells = append(cells, components.TableCell{Text: "·"})
		}
		if person.Direct > 0 {
			cells = append(cells, components.TableCell{HTML: components.Badge(components.BadgeProps{
				Label: strconv.Itoa(person.Direct) + " " + data.Labels.T("members.direct_count"),
				Variant: "outline",
			})})
		} else {
			cells = append(cells, components.TableCell{Text: "·"})
		}
		rows = append(rows, components.TableRow{Key: person.UserID, Cells: cells})
	}
	// The finish every list has: the panel's own sentences, a footer that counts
	// the people with the noun in the right form, and an empty result that names
	// who was looked for. The footer is drawn only where the size of the list is
	// known, and it is when this page holds all of it: the first page, with none
	// after it. A page of a longer list has no total to count, and says none.
	lines := data.Labels.TableLines()
	lines.Rows = data.Labels.Count(len(rows), "person") + "."
	lines.RowsOne, lines.RowsMany = lines.Rows, lines.Rows
	var pager *pagination.LengthAwarePage
	if data.Cursor == "" && data.Next == "" {
		pager = pagination.NewLengthAwarePage(len(rows), len(rows), max(len(rows), 1), 1, pagination.Options{Path: data.Prefix + "/users"})
	}
	empty := components.EmptyProps{
		Title: data.Labels.T("members.empty_title"),
		Message: data.Labels.T("members.empty_message"),
	}
	if data.Search != "" || data.Group != "" {
		lines.NoResult = data.Labels.T("members.none_found")
		empty = components.EmptyProps{
			Title: data.Labels.T("members.none_found"),
			Message: data.Labels.T("members.none_found_message"),
		}
	}
	return components.DataTableProps{
		ComponentProps: components.ComponentProps{Class: "mt-6"},
		ID: "permission-members",
		Label: data.Labels.T("members.title"),
		URL: data.Prefix + "/users",
		Caption: data.Labels.T("members.lead"),
		Columns: []components.TableColumn{
			{Label: personColumn(data), Key: "identifier"},
			{Label: data.Labels.T("noun.group_many"), Key: "groups", Hideable: true},
			{Label: data.Labels.T("member.direct_title"), Key: "direct", Hideable: true},
		},
		Rows: rows,
		Paginator: pager,
		HeaderMenu: true,
		Lines: lines,
		ColumnsLabel: data.Labels.T("control.columns"),
		SelectedLabel: data.Labels.T("table.selected_label"),
		Empty: empty,
	}
}

func membersNextURL(data IndexData) string {
	if data.Next == "" {
		return ""
	}
	q := url.Values{}
	q.Set("cursor", data.Next)
	if data.Search != "" {
		q.Set("q", data.Search)
	}
	if data.Group != "" {
		q.Set("group", data.Group)
	}
	return data.Prefix + "/users?" + q.Encode()
}
@endgo

@extends('layouts.app')

@section('content')
<section class="mx-auto w-full max-w-7xl px-4 py-8 sm:px-6 lg:px-8">
	<div class="flex flex-wrap items-start justify-between gap-4">
		<div>
			<h1 class="text-2xl font-semibold tracking-tight">{{ .Labels.T("members.title") }}</h1>
			<p class="text-muted-foreground mt-1 max-w-prose text-sm">{{ .Labels.T("members.lead") }}</p>
		</div>
		<nav class="flex flex-wrap items-center gap-2">
			<a class="btn" data-variant="outline" data-size="sm" href="{{ .Prefix }}/groups">{{ .Labels.T("groups.title") }}</a>
			<a class="btn" data-variant="outline" data-size="sm" href="{{ .Prefix }}/catalogue">{{ .Labels.T("catalogue.title") }}</a>
		</nav>
	</div>

	<form class="mt-8 flex flex-wrap items-end gap-2" method="get" action="{{ .Prefix }}/users">
		<div class="min-w-64 grow">
			{!! components.Label(components.LabelProps{For: "q", Text: .Labels.T("field.search")}) !!}
			{!! components.Input(components.InputProps{
				Name: "q", ID: "q", Type: "search", Value: .Search,
				Placeholder: .Labels.T("members.search_placeholder"),
			}) !!}
		</div>
		<div class="min-w-56">
			{!! components.Label(components.LabelProps{For: "group", Text: .Labels.T("noun.group_one")}) !!}
			{!! components.Select(components.SelectProps{
				Name: "group", Value: .Group, Options: groupOptions(.Groups),
				Placeholder: .Labels.T("members.all_groups"),
			}) !!}
		</div>
		{!! components.Button(components.ButtonProps{Label: .Labels.T("field.search"), Type: "submit", Variant: "outline"}) !!}
	</form>

	{!! components.DataTable(membersTable(.)) !!}

	@if(membersNextURL(.) != "")
		<div class="mt-6 flex justify-end">
			<a class="btn" data-variant="outline" data-size="sm" href="{{ membersNextURL(.) }}">{{ .Labels.T("control.next_page") }}</a>
		</div>
	@endif
</section>
@endsection
