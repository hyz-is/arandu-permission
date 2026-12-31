//go:build kyse

package groups

import (
	"github.com/arandu-io/kyse/components"

	permission "github.com/hyz-is/arandu-permission"
)

@go
// ShowData is what the handler hands this page.
//
// It is an alias, for the reason IndexData is one: the shape belongs beside the
// code that fills it.
type ShowData = permission.GroupPageData
@endgo

@extends('layouts.app')

@section('content')
	<section class="mx-auto w-full max-w-7xl px-4 py-8 sm:px-6 lg:px-8">
	<div class="flex flex-wrap items-start justify-between gap-4">
		<div>
			<h1 class="text-2xl font-semibold tracking-tight">{{ .Group.Name }}</h1>
			<p class="text-muted-foreground mt-1 font-mono text-xs">{{ .Group.Slug }}</p>
			@if(.Description != "")
				<p class="text-muted-foreground mt-2 max-w-prose text-sm">{{ .Description }}</p>
			@endif
		</div>
		<div class="flex items-center gap-2">
			@if(.System)
				{!! components.Badge(components.BadgeProps{Label: .Labels.T("group.system"), Variant: "secondary"}) !!}
			@endif
			<a class="btn" data-variant="outline" data-size="sm" href="{{ .Prefix }}/groups">{{ .Labels.T("control.back") }}</a>
		</div>
	</div>

	@if(.System)
		<div class="mt-6">
			{!! components.Alert(components.AlertProps{
				Title:   .Labels.T("group.system_title"),
				Message: .Labels.T("group.system_message"),
			}) !!}
		</div>
	@endif

	<section class="mt-10">
		<h2 class="text-lg font-semibold tracking-tight">{{ .Labels.T("field.name") }}</h2>
		<form class="mt-4 grid max-w-lg gap-4" ypy-put="{{ .Prefix }}/groups/{{ .Group.ID }}">
			@csrf
			<div>
				{!! components.Label(components.LabelProps{For: "name", Text: .Labels.T("field.name")}) !!}
				{!! components.Input(components.InputProps{
					Name:     "name",
					ID:       "name",
					Value:    .Group.Name,
					Required: true,
				}) !!}
			</div>
			<div>
				{!! components.Textarea(components.TextareaProps{
					Name:  "description",
					Label: .Labels.T("field.description"),
					Value: .Description,
					Rows:  3,
				}) !!}
			</div>
			{!! components.Button(components.ButtonProps{Label: .Labels.T("control.save"), Type: "submit"}) !!}
		</form>
	</section>

	{{-- The permissions of this group.
	     The form does not submit itself. It asks for a summary first, which is
	     swapped in below it, and the button on that summary is what writes --
	     so what somebody approves and what is applied are one computation of the
	     difference rather than two readings of the same intent. --}}
	<section class="mt-12 border-t pt-8">
		<h2 class="text-lg font-semibold tracking-tight">{{ .Labels.T("noun.permission_many") }}</h2>
		<p class="text-muted-foreground mt-1 text-sm">
			{{ .Labels.T("group.permissions_lead") }}
		</p>

		<form id="actions-form" class="mt-6"
		      ypy-post="{{ .Prefix }}/groups/{{ .Group.ID }}/summary"
		      ypy-target="#actions-summary"
		      ypy-swap="innerHTML">
			@csrf
			<input type="hidden" name="kind" value="actions">

			<div class="grid gap-8">
				@foreach(.Sections as section)
					<fieldset>
						<legend class="text-sm font-semibold tracking-tight">{{ .Labels.Domain(section.Domain) }}</legend>
						<div class="mt-3 grid gap-2 sm:grid-cols-2">
							@foreach(section.Choices as choice)
								{!! components.Checkbox(components.CheckboxProps{
									Name:     "value",
									ID:       "action-" + string(choice.Action),
									Label:    .Labels.Action(choice.Action),
									Hint:     string(choice.Action),
									Value:    string(choice.Action),
									Checked:  choice.Held,
									Disabled: .System,
								}) !!}
							@endforeach
						</div>
					</fieldset>
				@endforeach
			</div>

			@if(!.System)
				<div class="mt-6 flex items-center gap-3">
					{!! components.Button(components.ButtonProps{
						Label:   .Labels.T("control.review"),
						Type:    "submit",
						Variant: "outline",
					}) !!}
					<span class="text-muted-foreground text-xs">{{ .Labels.T("summary.warning") }}</span>
				</div>
			@endif
		</form>
		<div id="actions-summary" class="mt-6"></div>
	</section>

	<section class="mt-12 border-t pt-8">
		<h2 class="text-lg font-semibold tracking-tight">{{ .Labels.T("noun.member_many") }}</h2>
		<p class="text-muted-foreground mt-1 text-sm">
			{{ .Labels.T("group.members_lead") }}
		</p>

		<form id="members-form" class="mt-4 grid max-w-lg gap-4"
		      ypy-post="{{ .Prefix }}/groups/{{ .Group.ID }}/summary"
		      ypy-target="#members-summary"
		      ypy-swap="innerHTML">
			@csrf
			<input type="hidden" name="kind" value="members">

			<ul class="grid gap-2">
				@foreach(.Members as member)
					<li class="flex items-center justify-between gap-3">
						<span class="flex min-w-0 flex-col">
							@if(.People.Named(member))
								<a class="text-sm hover:underline" href="{{ .Prefix }}/users/{{ member }}">{{ .People.Label(member) }}</a>
							@else
								<a class="font-mono text-xs hover:underline" href="{{ .Prefix }}/users/{{ member }}">{{ member }}</a>
							@endif
							@if(.People.Detail(member) != "")
								<span class="text-muted-foreground text-xs">{{ .People.Detail(member) }}</span>
							@endif
						</span>
						<label class="text-muted-foreground flex items-center gap-2 text-xs">
							<input type="checkbox" name="value" value="{{ member }}" checked>
							{{ .Labels.T("control.keep") }}
						</label>
					</li>
				@endforeach
			</ul>

			<div>
				{!! components.Label(components.LabelProps{For: "value", Text: .Labels.T("group.add_member")}) !!}
				{!! components.Input(components.InputProps{
					Name:        "value",
					ID:          "value",
					Placeholder: .Labels.T("field.identifier"),
				}) !!}
			</div>

			{!! components.Button(components.ButtonProps{
				Label:   .Labels.T("control.review"),
				Type:    "submit",
				Variant: "outline",
			}) !!}
		</form>
		<div id="members-summary" class="mt-6"></div>
	</section>

	@if(!.System)
		<section class="mt-12 border-t pt-8">
			<h2 class="text-lg font-semibold tracking-tight">{{ .Labels.T("control.delete_group") }}</h2>
			<p class="text-muted-foreground mt-1 text-sm">
				{{ .Labels.T("group.delete_lead") }}
			</p>
			{{-- The question is a Dialog drawn here and opened by the button, never
			     a YPY question, which the browser draws as its own confirm box.
			     The Dialog posts the delete verb as _method, which the router
			     reads, so the form needs no ypy- attribute at all. --}}
			<div class="mt-4">
				{!! components.DialogTrigger(components.DialogTriggerProps{
					Dialog:  "delete-group",
					Label:   .Labels.T("control.delete_group"),
					Variant: "destructive",
				}) !!}
			</div>
			{!! components.Dialog(components.DialogProps{
				ID:             "delete-group",
				Title:          .Labels.T("control.delete_group"),
				Message:        .Labels.T("group.delete_confirm"),
				ConfirmLabel:   .Labels.T("control.delete"),
				ConfirmVariant: "destructive",
				CancelLabel:    .Labels.T("control.cancel"),
				Alert:          true,
				Action:         .Prefix + "/groups/" + .Group.ID,
				Method:         "DELETE",
				Token:          .Token,
			}) !!}
		</section>
	@endif
	</section>
@endsection
