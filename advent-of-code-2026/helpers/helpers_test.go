package helpers_test

import (
	"slices"
	"testing"

	"github.com/michael-duren/advent-of-code/advent-of-code-2026/helpers"
)

func TestFileToLines(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		path    string
		want    []string
		wantErr bool
	}{
		{
			name:    "test file",
			path:    "./testfile",
			want:    []string{"1", "2", "3"},
			wantErr: false,
		},
		{
			name:    "wrong path",
			path:    "./somefile/testfile",
			want:    []string{},
			wantErr: true,
		},
		{
			name:    "directory is not a readable text file",
			path:    ".",
			want:    []string{},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := helpers.FileToLines(tt.path)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("FileToLines() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("FileToLines() succeeded unexpectedly")
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("FileToLines() = %v, want %v", got, tt.want)
			}
		})
	}
}
