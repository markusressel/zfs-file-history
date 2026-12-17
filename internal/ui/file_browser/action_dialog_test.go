package file_browser

import (
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
	"zfs-file-history/internal/data"
	"zfs-file-history/internal/data/diff_state"
	"zfs-file-history/internal/testutil"
	"zfs-file-history/internal/ui/dialog"
	"zfs-file-history/internal/zfs"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type actionDialogTest struct {
	t           *testing.T
	app         *tview.Application
	screen      tcell.SimulationScreen
	fileBrowser *FileBrowserComponent
	dir         string
}

func newActionDialogTest(t *testing.T) *actionDialogTest {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0o644))

	app, screen := testutil.NewApp()
	fileBrowser := NewFileBrowser(app)
	testutil.StartApp(t, app, fileBrowser.GetLayout())

	ft := &actionDialogTest{t: t, app: app, screen: screen, fileBrowser: fileBrowser, dir: dir}
	testutil.OnUiThread(t, app, func() { fileBrowser.SetPath(dir, true) })
	require.Eventually(t, func() bool {
		selected := ""
		testutil.OnUiThread(t, app, func() {
			if selection := fileBrowser.GetSelection(); selection != nil {
				selected = selection.Name
			}
		})
		return selected == "a.txt"
	}, 5*time.Second, 20*time.Millisecond)
	return ft
}

// selectMenuOption opens the action menu of the selected file and selects the option with the given number.
func (ft *actionDialogTest) selectMenuOption(number rune) {
	testutil.Press(ft.t, ft.app, ft.screen, tcell.KeyEnter, 0)
	require.Eventually(ft.t, func() bool { return ft.hasDialog("ActionDialog") }, 2*time.Second, 20*time.Millisecond)
	testutil.Press(ft.t, ft.app, ft.screen, tcell.KeyRune, number)
	testutil.Press(ft.t, ft.app, ft.screen, tcell.KeyEnter, 0)
}

func (ft *actionDialogTest) hasDialog(name string) bool {
	has := false
	testutil.OnUiThread(ft.t, ft.app, func() {
		if pages, ok := ft.fileBrowser.GetLayout().(*tview.Pages); ok {
			has = pages.HasPage(name)
		}
	})
	return has
}

func setCreateSnapshot(t *testing.T, f func(path string) (string, error)) {
	testutil.Replace(t, &createSnapshot, f)
}

// Regression test: creating a snapshot from the file action menu emitted its event from the dialog's background
// goroutine, which made the main page update the UI off the UI thread and crashed the application.
func TestFileBrowser_CreateSnapshot(t *testing.T) {
	var mu sync.Mutex
	var createdForPath string
	setCreateSnapshot(t, func(path string) (string, error) {
		mu.Lock()
		defer mu.Unlock()
		createdForPath = path
		return "zfh-test", nil
	})

	ft := newActionDialogTest(t)

	type receivedEvent struct {
		name         string
		onUiThread   bool
		selectedName string
	}
	events := make(chan receivedEvent, 1)
	ft.fileBrowser.Events.Subscribe(func(event Event) {
		if e, ok := event.(SnapshotCreatedEvent); ok {
			received := receivedEvent{name: e.SnapshotName, onUiThread: testutil.IsOnUiThread(ft.app)}
			// listeners update the UI, like the main page does
			if selection := ft.fileBrowser.GetSelection(); selection != nil {
				received.selectedName = selection.Name
			}
			events <- received
		}
	})

	ft.selectMenuOption('1') // Create Snapshot

	select {
	case e := <-events:
		assert.Equal(t, "zfh-test", e.name)
		assert.True(t, e.onUiThread, "SnapshotCreatedEvent must be emitted on the UI thread")
		assert.Equal(t, "a.txt", e.selectedName)
	case <-time.After(5 * time.Second):
		t.Fatal("no SnapshotCreatedEvent")
	}
	mu.Lock()
	assert.Equal(t, ft.dir, createdForPath, "the snapshot is created for the current directory")
	mu.Unlock()
	assert.False(t, ft.hasDialog("ErrorDialog"))
}

func TestFileBrowser_CreateSnapshotError(t *testing.T) {
	setCreateSnapshot(t, func(path string) (string, error) {
		return "", errors.New("permission denied")
	})

	ft := newActionDialogTest(t)
	events := make(chan Event, 1)
	ft.fileBrowser.Events.Subscribe(func(event Event) {
		if _, ok := event.(SnapshotCreatedEvent); ok {
			events <- event
		}
	})

	ft.selectMenuOption('1') // Create Snapshot

	// the error is shown in a dialog (on the UI thread), no event is emitted
	require.Eventually(t, func() bool { return ft.hasDialog("ErrorDialog") }, 5*time.Second, 20*time.Millisecond)
	select {
	case <-events:
		t.Fatal("no SnapshotCreatedEvent expected")
	case <-time.After(100 * time.Millisecond):
	}
}

func TestFileBrowser_DeleteError(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can delete files in read-only directories")
	}
	ft := newActionDialogTest(t)
	// a file in a read-only directory cannot be deleted
	require.NoError(t, os.Chmod(ft.dir, 0o555))
	t.Cleanup(func() { _ = os.Chmod(ft.dir, 0o755) })

	ft.selectMenuOption('2') // Delete

	// the error is returned to the dialog, which shows it on the UI thread
	require.Eventually(t, func() bool { return ft.hasDialog("ErrorDialog") }, 5*time.Second, 20*time.Millisecond)
	assert.FileExists(t, filepath.Join(ft.dir, "a.txt"))
}

// Regression: an entry the snapshot does not have (only in the working copy) could be "restored", which deleted it,
// a folder with all its content, even with "Restore directory only".
func TestFileBrowser_RestoreOfAnAddedEntryDeletesNothing(t *testing.T) {
	ft := newActionDialogTest(t)
	path := filepath.Join(ft.dir, "a.txt")
	entry := &data.FileBrowserEntry{
		Name:      "a.txt",
		Type:      data.File,
		RealFile:  &data.RealFile{Name: "a.txt", Path: path},
		DiffState: diff_state.Added,
	}

	testutil.OnUiThread(t, ft.app, func() {
		ft.fileBrowser.currentSnapshot = &data.SnapshotBrowserEntry{Snapshot: &zfs.Snapshot{Name: "snap1", FullName: "pool/data@snap1"}}
		ft.fileBrowser.openRestoreDialog(entry)
		_ = ft.fileBrowser.runRestoreFileAction(entry, false)
	})
	testutil.WaitForUpdates(t, ft.app)

	assert.False(t, ft.hasDialog(string(dialog.RestoreFileDialogPage)), "there is nothing to restore")
	assert.False(t, ft.hasDialog(string(dialog.RestoreFileProgress)))
	// a restore would have deleted it in the background
	assert.Never(t, func() bool {
		_, err := os.Lstat(path)
		return err != nil
	}, 200*time.Millisecond, 20*time.Millisecond)
}
