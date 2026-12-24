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

import (
	"bytes"
	"context"
	"errors"
	"image"
	_ "image/gif"  // To make sure the decoder used for generating blurHashes recognizes gifs
	_ "image/jpeg" // To make sure the decoder used for generating blurHashes recognizes jpgs
	_ "image/png"  // To make sure the decoder used for generating blurHashes recognizes pngs
	"io"
	"slices"
	"strings"

	"code.vikunja.io/api/pkg/files"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/modules/imageutils"
	"code.vikunja.io/api/pkg/web"

	"github.com/bbrks/go-blurhash"
	"github.com/disintegration/imaging"
	"github.com/gabriel-vasile/mimetype"
	_ "golang.org/x/image/bmp" // To make sure the decoder used for generating blurHashes recognizes bmps
	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp" // To make sure the decoder used for generating blurHashes recognizes webps
	"xorm.io/xorm"
)

var AllowedImageMimes = []string{
	"image/jpeg",
	"image/png",
	"image/gif",
	"image/bmp",
	"image/webp",
}

type EncodedBackground struct {
	jpeg     []byte
	blurHash string
	filename string
}

func (bg *EncodedBackground) Size() int64 {
	return int64(len(bg.jpeg))
}

// May queue for decode capacity; call outside a transaction.
func PrepareBackground(ctx context.Context, src io.ReadSeeker, filename string) (*EncodedBackground, error) {
	mime, err := mimetype.DetectReader(src)
	if err != nil {
		return nil, err
	}
	if !strings.HasPrefix(mime.String(), "image") {
		return nil, ErrFileIsNoImage{Mime: mime.String()}
	}
	if !slices.ContainsFunc(AllowedImageMimes, mime.Is) {
		return nil, ErrFileUnsupportedImageFormat{Mime: mime.String()}
	}

	open := func() (io.ReadCloser, error) {
		if _, err := src.Seek(0, io.SeekStart); err != nil {
			return nil, err
		}
		return io.NopCloser(src), nil
	}
	bg := &EncodedBackground{filename: filename}
	buf := bytes.Buffer{}
	err = imageutils.Decode(ctx, open, func(img image.Image, _ string) error {
		dst := imaging.Fit(img, MaxBackgroundImageHeight, MaxBackgroundImageHeight, imaging.Lanczos)
		if err := imaging.Encode(&buf, dst, imaging.JPEG, imaging.JPEGQuality(80)); err != nil {
			return err
		}
		hash, err := createBlurHash(img)
		bg.blurHash = hash
		return err
	})
	if err != nil {
		if errors.Is(err, imageutils.ErrUndecodable) {
			return nil, ErrFileUnsupportedImageFormat{Mime: mime.String()}
		}
		return nil, err
	}
	bg.jpeg = buf.Bytes()
	return bg, nil
}

func SaveBackground(s *xorm.Session, auth web.Auth, project *models.Project, bg *EncodedBackground) error {
	f, err := files.CreateWithSession(s, bytes.NewReader(bg.jpeg), bg.filename, auth)
	if err != nil {
		return err
	}

	if err := project.DeleteBackgroundFileIfExists(s); err != nil {
		return err
	}

	project.BackgroundFileID = f.ID
	project.BackgroundBlurHash = bg.blurHash
	project.BackgroundInformation = &models.ProjectBackgroundType{Type: models.ProjectBackgroundUpload}

	return models.SetProjectBackground(s, project.ID, f, bg.blurHash)
}

func createBlurHash(src image.Image) (hash string, err error) {
	dst := image.NewRGBA(image.Rect(0, 0, 32, 32))
	draw.NearestNeighbor.Scale(dst, dst.Rect, src, src.Bounds(), draw.Over, nil)

	return blurhash.Encode(4, 3, dst)
}
