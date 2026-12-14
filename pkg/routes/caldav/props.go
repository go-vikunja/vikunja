// Vikunja is a to-do list application to facilitate your life.
// Copyright 2018-present Vikunja and contributors. All rights reserved.
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package caldav

import (
	"encoding/xml"
	"net/url"
	"path"
	"slices"
	"strconv"
	"time"

	caldavpkg "code.vikunja.io/api/pkg/caldav"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/user"
)

type propContext struct {
	principal string
	minimal   bool
}

// Prefer: return=minimal (RFC 8144 §3) leaves out the 404 propstat.
func (ctx propContext) response(href string, found []prop, missing []xml.Name) msResponse {
	if ctx.minimal {
		missing = nil
	}
	return propResponse(href, found, missing)
}

// propDef answers one property of a resource; ok is false where the resource does not have it.
type propDef struct {
	name    xml.Name
	resolve func(ctx propContext) (value propValue, ok bool)
}

// davResource is a resource whose properties are loaded and can be answered without a query.
type davResource struct {
	href  string
	props []propDef
}

func resolveProp(ctx propContext, props []propDef, name xml.Name) (propValue, bool) {
	for _, def := range props {
		if def.name == name {
			return def.resolve(ctx)
		}
	}
	return nil, false
}

func resolveProps(ctx propContext, props []propDef, names []xml.Name) (found []prop, missing []xml.Name) {
	for _, name := range names {
		if value, has := resolveProp(ctx, props, name); has {
			found = append(found, prop{
				name:  name,
				value: value,
			})
			continue
		}
		missing = append(missing, name)
	}
	return found, missing
}

// answer lists what the resource has; anything else a client asks for is not found.
func (r davResource) answer(ctx propContext, req propfindRequest) msResponse {
	switch req := req.(type) {
	case propRequest:
		found, missing := resolveProps(ctx, r.props, req.names)
		return ctx.response(r.href, found, missing)
	case allPropRequest:
		var found []prop
		answered := map[xml.Name]bool{}
		for _, def := range r.props {
			// Not owed to allprop (RFC 4918 §9.1, RFC 4791 §9.6); it would send every task body on Depth: 1.
			if def.name == propCalendarData {
				continue
			}
			if value, has := def.resolve(ctx); has {
				found = append(found, prop{
					name:  def.name,
					value: value,
				})
				answered[def.name] = true
			}
		}
		included, missing := resolveProps(ctx, r.props, slices.DeleteFunc(slices.Clone(req.include), func(n xml.Name) bool { return answered[n] }))
		return ctx.response(r.href, append(found, included...), missing)
	case propNameRequest:
		var names []prop
		for _, def := range r.props {
			if def.name == propCalendarData {
				continue
			}
			if _, has := def.resolve(ctx); has {
				names = append(names, prop{name: def.name})
			}
		}
		return propResponse(r.href, names, nil)
	}
	return propResponse(r.href, nil, nil)
}

var (
	propResourceType         = davName("resourcetype")
	propDisplayName          = davName("displayname")
	propCurrentUserPrincipal    = davName("current-user-principal")
	propCurrentUserPrivilegeSet = davName("current-user-privilege-set")
	propSupportedReportSet      = davName("supported-report-set")
	propPrincipalURL         = davName("principal-URL")
	propOwner                = davName("owner")
	propGetContentType       = davName("getcontenttype")
	propGetContentLength     = davName("getcontentlength")
	propGetETag              = davName("getetag")
	propGetLastModified      = davName("getlastmodified")
	propSyncToken            = davName("sync-token")
	propGetCTag              = xml.Name{
		Space: nsCalendarServer,
		Local: "getctag",
	}
	propCalendarHomeSet     = calDAVName("calendar-home-set")
	propCalendarUserAddress = calDAVName("calendar-user-address-set")
	propSupportedComponents = calDAVName("supported-calendar-component-set")
	propCalendarData        = calDAVName("calendar-data")
	propCalendarColor       = xml.Name{
		Space: "http://apple.com/ns/ical/",
		Local: "calendar-color",
	}
)

var (
	collectionType = element{name: davName("collection")}
	principalType  = element{name: davName("principal")}
	calendarType   = element{name: calDAVName("calendar")}

	supportedComponents = elementsValue{
		{
			name: calDAVName("comp"),
			attrs: []attr{
				{
					name:  "name",
					value: "VCALENDAR",
				},
			},
		},
		{
			name: calDAVName("comp"),
			attrs: []attr{
				{
					name:  "name",
					value: "VTODO",
				},
			},
		},
	}

	supportedCollectionReports = elementsValue{
		supportedReportElement(calDAVName("calendar-query")),
		supportedReportElement(calDAVName("calendar-multiget")),
		supportedReportElement(davName("sync-collection")),
	}
)

func supportedReportElement(name xml.Name) element {
	return element{
		name: davName("supported-report"),
		children: []element{
			{
				name:     davName("report"),
				children: []element{{name: name}},
			},
		},
	}
}

func privilegeElement(name xml.Name) element {
	return element{
		name:     davName("privilege"),
		children: []element{{name: name}},
	}
}

func collectionPrivileges(access caldavpkg.Access) elementsValue {
	privs := elementsValue{
		privilegeElement(davName("read")),
	}
	if access.WriteObjects {
		privs = append(privs,
			privilegeElement(davName("write")),
			privilegeElement(davName("write-content")),
			privilegeElement(davName("bind")),
			privilegeElement(davName("unbind")),
		)
	}
	if access.SetColor {
		privs = append(privs, privilegeElement(davName("write-properties")))
	}
	return privs
}

func fixed(name xml.Name, v propValue) propDef {
	return propDef{
		name: name,
		resolve: func(propContext) (propValue, bool) {
			return v, true
		},
	}
}

func textIfSet(s string) (propValue, bool) {
	return textValue(s), s != ""
}

func modTime(t time.Time) (propValue, bool) {
	if t.IsZero() {
		return nil, false
	}
	return textValue(lastModified(t)), true
}

func ownerPrincipal(owner *user.User) (propValue, bool) {
	if owner == nil {
		return nil, false
	}
	return hrefValue(principalPathForUser(owner.Username)), true
}

func currentUser(name xml.Name) propDef {
	return propDef{
		name: name,
		resolve: func(ctx propContext) (propValue, bool) {
			return hrefValue(ctx.principal), true
		},
	}
}

// What /dav/, the principal and the home set answer alike. RFC 4791 §6.2.1, RFC 3744 §4.2: all of them
// carry the home set and principal URL, where clients start discovery (#2417).
func discoveryResource(href string, resourceType elementsValue, userAddress bool) davResource {
	name, _ := url.PathUnescape(path.Base(href))
	props := []propDef{
		fixed(propResourceType, resourceType),
		fixed(propDisplayName, textValue(name)),
		currentUser(propCurrentUserPrincipal),
		fixed(propSupportedComponents, supportedComponents),
		fixed(propGetContentType, textValue(contentTypeCollection)),
	}
	if userAddress {
		// Without scheduling there is no mailto: address to give, so the principal is the address.
		props = append(props, currentUser(propCalendarUserAddress))
	}
	return davResource{
		href: href,
		props: append(props,
			// No trailing slash: clients have stored it that way.
			fixed(propCalendarHomeSet, hrefValue(ProjectBasePath)),
			currentUser(propPrincipalURL),
		),
	}
}

func entryResource(href string) davResource {
	return discoveryResource(href, elementsValue{collectionType}, true)
}

func principalResource(href string) davResource {
	return discoveryResource(href, elementsValue{collectionType, principalType}, true)
}

func homeSetResource(href string) davResource {
	return discoveryResource(href, elementsValue{collectionType}, false)
}

type collectionResource struct {
	href      string
	project   *models.Project
	owner     *user.User
	etag      string
	syncToken string
	access    caldavpkg.Access
}

func newCollectionResource(info *caldavpkg.CalendarInfo, access caldavpkg.Access) *collectionResource {
	project := info.Calendar.Project()
	return &collectionResource{
		href:      collectionHref(project.ID),
		project:   project,
		owner:     info.Owner,
		etag:      info.ETag,
		syncToken: info.SyncToken(),
		access:    access,
	}
}

func (r *collectionResource) dav() davResource {
	return davResource{
		href: r.href,
		props: []propDef{
			fixed(propResourceType, elementsValue{collectionType, calendarType}),
			fixed(propDisplayName, textValue(r.project.Title)),
			{
				name: propCalendarColor,
				resolve: func(propContext) (propValue, bool) {
					return textIfSet(caldavpkg.AppleColor(r.project.HexColor))
				},
			},
			currentUser(propCurrentUserPrincipal),
			fixed(propCurrentUserPrivilegeSet, collectionPrivileges(r.access)),
			fixed(propSupportedReportSet, supportedCollectionReports),
			fixed(propSupportedComponents, supportedComponents),
			fixed(propGetContentType, textValue(contentTypeCollection)),
			{
				name: propOwner,
				resolve: func(propContext) (propValue, bool) {
					return ownerPrincipal(r.owner)
				},
			},
			fixed(propGetETag, textValue(r.etag)),
			fixed(propGetCTag, textValue(r.etag)),
			fixed(propSyncToken, textValue(r.syncToken)),
			{
				name: propGetLastModified,
				resolve: func(propContext) (propValue, bool) {
					return modTime(r.project.Updated)
				},
			},
		},
	}
}

type taskResource struct {
	href  string
	task  *models.Task
	owner *user.User
	// Rendering costs as much as a GET, so it happens at most once per resource.
	rendered *string
}

// memberResources answers each href once: tasks.uid is not unique. Like GET, the lowest task ID wins.
func memberResources(projectID int64, owner *user.User, tasks []*models.Task) []*taskResource {
	resources := make([]*taskResource, 0, len(tasks))
	byHref := make(map[string]*taskResource, len(tasks))
	for _, task := range tasks {
		href := taskURL(projectID, task)
		if r, dup := byHref[href]; dup {
			if task.ID < r.task.ID {
				r.task = task
			}
			continue
		}
		r := &taskResource{
			href:  href,
			task:  task,
			owner: owner,
		}
		byHref[href] = r
		resources = append(resources, r)
	}
	return resources
}

func (r *taskResource) content() string {
	if r.rendered == nil {
		content := caldavpkg.RenderTask(r.task)
		r.rendered = &content
	}
	return *r.rendered
}

// Rendered only once written, so propname need not render the task.
type contentLength struct{ r *taskResource }

func (v contentLength) writeValue(w *xmlWriter) { w.text(strconv.Itoa(len(v.r.content()))) }

func (r *taskResource) dav() davResource {
	etag := textValue(caldavpkg.TaskETag(r.task))
	return davResource{
		href: r.href,
		props: []propDef{
			fixed(propResourceType, nil),
			fixed(propDisplayName, textValue(r.task.Title)),
			currentUser(propCurrentUserPrincipal),
			fixed(propGetContentType, textValue(contentTypeTask)),
			{
				name: propOwner,
				resolve: func(propContext) (propValue, bool) {
					return ownerPrincipal(r.owner)
				},
			},
			fixed(propGetETag, etag),
			fixed(propGetCTag, etag),
			{
				name: propGetLastModified,
				resolve: func(propContext) (propValue, bool) {
					return modTime(r.task.Updated)
				},
			},
			fixed(propGetContentLength, contentLength{r}),
			{
				name: propCalendarData,
				resolve: func(propContext) (propValue, bool) {
					return textValue(r.content()), true
				},
			},
		},
	}
}
