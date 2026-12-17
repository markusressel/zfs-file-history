package dialog

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"zfs-file-history/internal/data"
	"zfs-file-history/internal/testutil"
	"zfs-file-history/internal/zfs"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"github.com/stretchr/testify/assert"
)

func TestRestoreFileProgressDialog(t *testing.T) {
	app, _ := testutil.NewApp()
	file := &data.FileBrowserEntry{
		Name: "test.txt",
		SnapshotFiles: []*data.SnapshotFile{
			{
				Path: "/pool/ds1/.zfs/snapshot/snap1/test.txt",
				Snapshot: &zfs.Snapshot{
					Name: "snap1",
					ParentDataset: &zfs.Dataset{
						Path:          "/pool/ds1",
						HiddenZfsPath: "/pool/ds1/.zfs",
					},
				},
			},
		},
	}

	d := NewRestoreFileProgressDialog(app, file, false)

	assert.Equal(t, string(RestoreFileProgress), d.GetName())
	assert.NotNil(t, d.GetLayout())
	assert.NotNil(t, d.GetActionChannel())

	// Wait briefly to allow background goroutine and handleError to execute
	time.Sleep(100 * time.Millisecond)

	d.Close()
}

func TestRestoreFileProgressDialog_AbsentFile(t *testing.T) {
	app, _ := testutil.NewApp()
	tempFile := filepath.Join(t.TempDir(), "to_delete.txt")
	err := os.WriteFile(tempFile, []byte("hello"), 0644)
	assert.NoError(t, err)

	file := &data.FileBrowserEntry{
		Name: "to_delete.txt",
		SnapshotFiles: []*data.SnapshotFile{
			{
				Path:         "", // empty path means absent in snapshot
				OriginalPath: tempFile,
				Snapshot: &zfs.Snapshot{
					Name: "snap1",
					ParentDataset: &zfs.Dataset{
						Path:          "/pool/ds1",
						HiddenZfsPath: "/pool/ds1/.zfs",
					},
				},
			},
		},
	}

	d := NewRestoreFileProgressDialog(app, file, false)
	assert.Equal(t, string(RestoreFileProgress), d.GetName())

	time.Sleep(100 * time.Millisecond)

	d.Close()

	// Assert the working copy was deleted
	assert.NoFileExists(t, tempFile)
}

// Regression: an entry without a version in a snapshot made the dialog panic (it read the first one without a check).
func TestRestoreFileProgressDialog_WithoutSnapshotFile(t *testing.T) {
	app, screen, pages, _ := startDialogTestApp(t)
	realPath := filepath.Join(t.TempDir(), "new.txt")
	assert.NoError(t, os.WriteFile(realPath, []byte("hello"), 0644))
	file := &data.FileBrowserEntry{
		Name:     "new.txt",
		RealFile: &data.RealFile{Name: "new.txt", Path: realPath},
	}

	testutil.OnUiThread(t, app, func() {
		ShowDialogOnPages(app, pages, NewRestoreFileProgressDialog(app, file, false), nil)
	})
	testutil.WaitForText(t, app, screen, "nothing to restore", 3*time.Second)
	assert.FileExists(t, realPath, "nothing is deleted")
}

// Regression: the dialog kept the height of the description, so only the first line of a longer error was shown.
func TestRestoreFileProgressDialog_ShowsTheWholeError(t *testing.T) {
	app, screen, pages, _ := startDialogTestApp(t)
	longPath := "/pool/ds1/.zfs/snapshot/snap1/" + strings.Repeat("a-long-folder-name/", 4) + "test.txt"
	file := &data.FileBrowserEntry{
		Name: "test.txt",
		SnapshotFiles: []*data.SnapshotFile{{
			Path: longPath,
			Snapshot: &zfs.Snapshot{
				Name:          "snap1",
				ParentDataset: &zfs.Dataset{Path: "/pool/ds1", HiddenZfsPath: "/pool/ds1/.zfs"},
			},
		}},
	}

	testutil.OnUiThread(t, app, func() {
		ShowDialogOnPages(app, pages, NewRestoreFileProgressDialog(app, file, false), nil)
	})
	// the error is shown in lines of the dialog, so its end is shown as well
	assert.Eventually(t, func() bool {
		text := testutil.ScreenText(t, app, screen)
		return strings.Contains(text, "Failed!") && strings.Contains(text, "test.txt: no such file or") &&
			strings.Contains(text, "directory")
	}, 3*time.Second, 20*time.Millisecond, "the end of the error is shown")
}

// The restore of a folder can be cancelled with q while it runs (Esc as well); the dialog stays and tells what was
// restored, and is closed with Esc once the restore stopped.
func TestRestoreFileProgressDialog_Cancel(t *testing.T) {
	app, screen, pages, _ := startDialogTestApp(t)
	counting := make(chan struct{})
	testutil.Replace(t, &countRestoreEntries, func(ctx context.Context, srcPath string) (int, error) {
		close(counting)
		<-ctx.Done()
		return 0, ctx.Err()
	})
	file := &data.FileBrowserEntry{
		Name: "folder",
		SnapshotFiles: []*data.SnapshotFile{{
			Path: "/pool/ds1/.zfs/snapshot/snap1/folder",
			Snapshot: &zfs.Snapshot{
				Name:          "snap1",
				ParentDataset: &zfs.Dataset{Path: "/pool/ds1", HiddenZfsPath: "/pool/ds1/.zfs"},
			},
		}},
	}
	testutil.OnUiThread(t, app, func() {
		ShowDialogOnPages(app, pages, NewRestoreFileProgressDialog(app, file, true), nil)
	})
	<-counting
	assert.Contains(t, testutil.ScreenText(t, app, screen), "Press 'q' or Esc to cancel")

	testutil.Type(t, app, screen, "q")
	testutil.WaitForText(t, app, screen, "Cancelled: nothing was restored.", 3*time.Second)
	testutil.Press(t, app, screen, tcell.KeyEscape, 0)
	assert.Eventually(t, func() bool {
		return !strings.Contains(testutil.ScreenText(t, app, screen), "Cancelled")
	}, 3*time.Second, 20*time.Millisecond, "closed")
}

// startDialogTestApp runs an app with a focused list on its pages, to show dialogs on.
func startDialogTestApp(t *testing.T) (*tview.Application, tcell.SimulationScreen, *tview.Pages, *tview.List) {
	app, screen := testutil.NewApp(testutil.WithSize(80, 24))
	list := tview.NewList().AddItem("entry", "", 0, nil)
	pages := tview.NewPages().AddPage("main", list, true, true)
	app.SetRoot(pages, true).SetFocus(list)
	testutil.RunApp(t, app)
	return app, screen, pages, list
}
