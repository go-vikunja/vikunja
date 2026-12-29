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

package files

import (
	"bytes"
	"context"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/db"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestFileStorageIntegration tests end-to-end file storage and retrieval
// with S3/MinIO storage backend. This test specifically validates S3 functionality
// and will fail if S3 is not properly configured.
func TestFileStorageIntegration(t *testing.T) {
	// Ensure S3 is configured for this test
	if config.FilesType.GetString() != "s3" {
		t.Skip("Skipping S3 integration tests - VIKUNJA_FILES_TYPE must be set to 's3'")
	}

	// Validate S3 configuration is present
	if config.FilesS3Endpoint.GetString() == "" {
		t.Fatal("S3 integration test requires VIKUNJA_FILES_S3_ENDPOINT to be set")
	}

	t.Run("Initialize file handler with s3", func(t *testing.T) {
		err := InitFileHandler(context.Background())
		require.NoError(t, err, "Failed to initialize file handler with type: s3")
		assert.NotNil(t, storage, "File storage should be initialized")
	})

	t.Run("Create and retrieve file with s3", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)

		// Test data
		testContent := []byte("This is a test file for storage integration testing with s3")
		testFileName := "integration-test-file.txt"
		testAuth := &testauth{id: 1}

		// Create file
		fileReader := bytes.NewReader(testContent)
		createdFile, err := createCommitted(fileReader, testFileName, uint64(len(testContent)), testAuth)
		require.NoError(t, err, "Failed to create file")
		require.NotNil(t, createdFile, "Created file should not be nil")
		assert.Positive(t, createdFile.ID, "File ID should be assigned")
		assert.Equal(t, testFileName, createdFile.Name, "File name should match")
		assert.Equal(t, uint64(len(testContent)), createdFile.Size, "File size should match")
		assert.Equal(t, int64(1), createdFile.CreatedByID, "Creator ID should match")

		// Load file metadata from database
		s := db.NewSession()
		defer s.Close()
		loadedFile := &File{ID: createdFile.ID}
		err = loadedFile.LoadFileMetaByID(s)
		require.NoError(t, err, "Failed to load file metadata")
		assert.Equal(t, testFileName, loadedFile.Name, "Loaded file name should match")
		assert.Equal(t, uint64(len(testContent)), loadedFile.Size, "Loaded file size should match")

		// Load and verify file content
		err = loadedFile.LoadFileByID()
		require.NoError(t, err, "Failed to load file content")
		require.NotNil(t, loadedFile.File, "File handle should not be nil")

		retrievedContent, err := io.ReadAll(loadedFile.File)
		require.NoError(t, err, "Failed to read file content")
		assert.Equal(t, testContent, retrievedContent, "Retrieved content should match original")

		_ = loadedFile.File.Close()

		// Verify file exists in storage
		fileInfo, err := FileStat(loadedFile)
		require.NoError(t, err, "File should exist in storage")
		assert.NotNil(t, fileInfo, "File info should not be nil")

		// Delete file
		err = loadedFile.Delete(s)
		require.NoError(t, err, "Failed to delete file")

		// Verify file is deleted from storage
		_, err = FileStat(loadedFile)
		require.Error(t, err, "File should not exist after deletion")
		assert.True(t, os.IsNotExist(err), "Error should indicate file does not exist")
	})

	t.Run("Create multiple files with s3", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)

		testAuth := &testauth{id: 1}
		fileIDs := make([]int64, 0, 3)

		// Create multiple files
		for i := 1; i <= 3; i++ {
			content := []byte("Test file content number " + string(rune('0'+i)))
			fileName := "test-file-" + string(rune('0'+i)) + ".txt"

			file, err := createCommitted(bytes.NewReader(content), fileName, uint64(len(content)), testAuth)
			require.NoError(t, err, "Failed to create file %d", i)
			fileIDs = append(fileIDs, file.ID)
		}

		// Verify all files exist and can be retrieved
		for i, fileID := range fileIDs {
			file := &File{ID: fileID}
			err := file.LoadFileByID()
			require.NoError(t, err, "Failed to load file %d", i+1)

			content, err := io.ReadAll(file.File)
			require.NoError(t, err, "Failed to read file %d", i+1)
			expectedContent := "Test file content number " + string(rune('0'+i+1))
			assert.Equal(t, []byte(expectedContent), content, "Content should match for file %d", i+1)

			_ = file.File.Close()
		}

		// Clean up: delete all files
		s := db.NewSession()
		defer s.Close()
		for _, fileID := range fileIDs {
			file := &File{ID: fileID}
			err := file.Delete(s)
			require.NoError(t, err, "Failed to delete file")
		}
	})

	t.Run("Handle large file with s3", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)

		testAuth := &testauth{id: 1}
		// Create a 1MB file
		largeContent := bytes.Repeat([]byte("X"), 1024*1024)
		fileName := "large-test-file.bin"

		file, err := createCommitted(bytes.NewReader(largeContent), fileName, uint64(len(largeContent)), testAuth)
		require.NoError(t, err, "Failed to create large file")
		assert.Equal(t, uint64(len(largeContent)), file.Size, "File size should match")

		// Retrieve and verify
		loadedFile := &File{ID: file.ID}
		err = loadedFile.LoadFileByID()
		require.NoError(t, err, "Failed to load large file")

		retrievedContent, err := io.ReadAll(loadedFile.File)
		require.NoError(t, err, "Failed to read large file")
		assert.Len(t, retrievedContent, len(largeContent), "Retrieved file size should match")
		assert.Equal(t, largeContent, retrievedContent, "Large file content should match")

		_ = loadedFile.File.Close()

		// Clean up
		s := db.NewSession()
		defer s.Close()
		err = loadedFile.Delete(s)
		require.NoError(t, err, "Failed to delete large file")
	})

	t.Run("Store previews with s3", func(t *testing.T) {
		assertStoresPreviews(t, storage)
	})

	t.Run("Remove previews with a file with s3", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		file, err := createCommitted(bytes.NewReader([]byte("content")), "previewed.txt", 7, &testauth{id: 1})
		require.NoError(t, err)
		without, err := createCommitted(bytes.NewReader([]byte("content")), "not-previewed.txt", 7, &testauth{id: 1})
		require.NoError(t, err)
		require.NoError(t, file.SavePreview(PreviewSmall, []byte("preview")))
		require.NoError(t, file.SavePreview(PreviewExtraLarge, []byte("preview")))

		require.NoError(t, file.Delete(s))
		require.NoError(t, without.Delete(s))

		for _, size := range StoredPreviewSizes {
			_, _, err := file.OpenPreview(size)
			require.ErrorIs(t, err, fs.ErrNotExist, "size %s", size)
		}
	})

	t.Run("File not found with s3", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)

		// Try to load a file that doesn't exist
		nonExistentFile := &File{ID: 999999}
		err := nonExistentFile.LoadFileByID()
		require.Error(t, err, "Loading non-existent file should error")
		assert.True(t, IsErrFileDoesNotExist(err), "Error should be ErrFileDoesNotExist")

		// Try to load metadata for non-existent file
		s := db.NewSession()
		defer s.Close()
		err = nonExistentFile.LoadFileMetaByID(s)
		require.Error(t, err, "Loading metadata for non-existent file should error")
		assert.True(t, IsErrFileDoesNotExist(err), "Error should be ErrFileDoesNotExist")
	})
}

// TestInitFileHandler_S3Configuration tests S3 configuration validation
func TestInitFileHandler_S3Configuration(t *testing.T) {
	resetFilesStateAfterTest(t)

	t.Run("valid S3 configuration", func(t *testing.T) {
		config.FilesType.Set("s3")
		config.FilesS3Endpoint.Set("https://s3.amazonaws.com")
		config.FilesS3Bucket.Set("test-bucket")
		config.FilesS3Region.Set("us-east-1")
		config.FilesS3AccessKey.Set("test-access-key")
		config.FilesS3SecretKey.Set("test-secret-key")

		// With valid configuration, InitFileHandler will succeed at config parsing
		// but fail at storage validation (since the S3 endpoint isn't real).
		// The error should be from validation, not from config parsing.
		err := InitFileHandler(context.Background())
		require.Error(t, err)
		assert.Contains(t, err.Error(), "storage validation failed")
	})

	t.Run("missing S3 endpoint", func(t *testing.T) {
		config.FilesType.Set("s3")
		config.FilesS3Endpoint.Set("")
		config.FilesS3Bucket.Set("test-bucket")
		config.FilesS3AccessKey.Set("test-access-key")
		config.FilesS3SecretKey.Set("test-secret-key")

		// This should return an error for missing endpoint
		err := InitFileHandler(context.Background())
		require.Error(t, err)
		assert.Contains(t, err.Error(), "endpoint")
	})

	t.Run("missing S3 bucket", func(t *testing.T) {
		config.FilesType.Set("s3")
		config.FilesS3Endpoint.Set("https://s3.amazonaws.com")
		config.FilesS3Bucket.Set("")
		config.FilesS3AccessKey.Set("test-access-key")
		config.FilesS3SecretKey.Set("test-secret-key")

		// This should return an error for missing bucket
		err := InitFileHandler(context.Background())
		require.Error(t, err)
		assert.Contains(t, err.Error(), "bucket")
	})

	t.Run("missing S3 access key", func(t *testing.T) {
		config.FilesType.Set("s3")
		config.FilesS3Endpoint.Set("https://s3.amazonaws.com")
		config.FilesS3Bucket.Set("test-bucket")
		config.FilesS3AccessKey.Set("")
		config.FilesS3SecretKey.Set("test-secret-key")

		// This should return an error for missing access key
		err := InitFileHandler(context.Background())
		require.Error(t, err)
		assert.Contains(t, err.Error(), "access key")
	})

	t.Run("missing S3 secret key", func(t *testing.T) {
		config.FilesType.Set("s3")
		config.FilesS3Endpoint.Set("https://s3.amazonaws.com")
		config.FilesS3Bucket.Set("test-bucket")
		config.FilesS3AccessKey.Set("test-access-key")
		config.FilesS3SecretKey.Set("")

		// This should return an error for missing secret key
		err := InitFileHandler(context.Background())
		require.Error(t, err)
		assert.Contains(t, err.Error(), "secret key")
	})
}

func TestInitFileHandler_LocalFilesystem(t *testing.T) {
	resetFilesStateAfterTest(t)

	// Test with local filesystem using writable temp directory
	config.FilesType.Set("local")
	config.FilesBasePath.Set(t.TempDir())

	// This should not return an error
	err := InitFileHandler(context.Background())
	require.NoError(t, err)

	// Verify that storage is initialized
	assert.NotNil(t, storage)
}

func TestValidateFileStorageS3HonorsContext(t *testing.T) {
	originalStorage := storage
	originalType := config.FilesType.GetString()
	t.Cleanup(func() {
		storage = originalStorage
		config.FilesType.Set(originalType)
	})

	config.FilesType.Set("s3")
	storage = newS3Storage("test-bucket", "", s3.New(s3.Options{
		Region:       "us-east-1",
		BaseEndpoint: aws.String("http://10.255.255.1:9999"),
	}))

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	done := make(chan error, 1)
	go func() {
		done <- ValidateFileStorage(ctx)
	}()

	select {
	case err := <-done:
		require.Error(t, err)
		require.ErrorIs(t, err, context.Canceled)
	case <-time.After(5 * time.Second):
		t.Fatal("ValidateFileStorage ignored the cancelled context")
	}
}

func TestS3Storage_EnsureAndValidateBasePath(t *testing.T) {
	s := newS3Storage("bucket", "files", nil)

	require.NoError(t, s.Ensure())
	require.NoError(t, s.ValidateBasePath())
}

func TestS3Storage_OpenWithoutContentLength(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("chunked"))
		// Flushing early makes net/http respond chunked, without a Content-Length.
		w.(http.Flusher).Flush()
	}))
	t.Cleanup(server.Close)

	s := newS3Storage("bucket", "", s3.New(s3.Options{
		Region:       "us-east-1",
		BaseEndpoint: aws.String(server.URL),
		UsePathStyle: true,
		Credentials:  aws.AnonymousCredentials{},
	}))

	t.Run("Open", func(t *testing.T) {
		content, err := s.Open("file")
		require.NoError(t, err)
		defer content.Close()
		body, err := io.ReadAll(content)
		require.NoError(t, err)
		assert.Equal(t, "chunked", string(body))
	})

	t.Run("OpenWithSize", func(t *testing.T) {
		content, size, err := s.OpenWithSize("file")
		require.NoError(t, err)
		defer content.Close()
		assert.Equal(t, int64(-1), size)
	})
}
