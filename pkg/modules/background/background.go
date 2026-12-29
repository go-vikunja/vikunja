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

package background

// Image represents an image which can be used as a project background
type Image struct {
	ID       string `json:"id" doc:"The provider-specific id of the image; pass this back to set it as a background."`
	URL      string `json:"url" doc:"The full-size URL of the image."`
	Thumb    string `json:"thumb,omitempty" doc:"A thumbnail URL of the image, if the provider supplies one."`
	BlurHash string `json:"blur_hash" doc:"A BlurHash placeholder for the image."`
	// This can be used to supply extra information from an image provider to clients
	Info interface{} `json:"info,omitempty" doc:"Provider-specific extra information about the image (e.g. the Unsplash author for attribution)."`
}

const MaxBackgroundImageHeight = 3840
