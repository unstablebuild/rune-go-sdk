// Copyright 2026 Unstable Build, LLC.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package browserapi

import (
	"context"
	"errors"
	"io"

	"github.com/unstablebuild/rune-go-sdk/api/workspaceapi"
	"github.com/unstablebuild/rune-go-sdk/component"
	"github.com/unstablebuild/rune-go-sdk/handler"
	"github.com/unstablebuild/rune-go-sdk/term"
	"github.com/unstablebuild/rune-go-sdk/tui"
)

// Handler adds Close to a tui.Handler. Close must be idempotent.
type Handler interface {
	tui.Handler
	Close() error
}

// Floating is a Handler used for Floating windows.
// See handler.Floating for more details.
type Floating interface {
	Handler
	handler.Floating
}

// Window is the interface that represents
// a closeable window in a WindowManager.
type Window interface {
	WindowID() uint64
}

// Orientation represents a window orientation.
type Orientation uint8

const (
	// OrientationDefault represents the default window orientation.
	OrientationDefault Orientation = iota
	// OrientationTop sets the component at the top.
	OrientationTop
	// OrientationBottom sets the component at the bottom.
	OrientationBottom
	// OrientationLeft sets the component on the left.
	OrientationLeft
	// OrientationRight sets the component on the right.
	OrientationRight
)

// BarFrame represents the different options for creating a bar.
type BarFrame uint8

const (
	// BarFrameDefault signals that the bar should use the default frame
	// configuration of the WindowManager.
	BarFrameDefault BarFrame = iota
	// BarFrameAlways signals that the bar should always be framed,
	// regardless of the WindowManager configuration.
	BarFrameAlways
	// BarFrameNever signals that the bar should never be framed,
	// regardless of the WindowManager configuration.
	BarFrameNever
)

// BarConfig defines the configuration for a Bar
// created bia WindowManager.Bar.
type BarConfig struct {
	Orientation Orientation
	Size        int
	Frame       BarFrame
}

// WindowManager is the interface that groups tile
// window management methods.
type WindowManager interface {
	// Focus returns the current Window in focus.
	Focus() (Window, error)

	// Split splits the current window in focus in two, and installs
	// Handler in the new window.
	Split(Orientation, Window, Handler) (Window, error)

	// Floating creates a new floating window at coordinates,
	// with static width and height.
	// If h is a resource handle such as the one Open returns, the window
	// shows that resource at a size the WindowManager chooses, and fails
	// with ErrTabNotFree if the resource is already shown in a window.
	Floating(h Floating, cfg FloatingConfig) (Window, error)

	// Bar creates a status bar with Orientation and Handler.
	// Bars differ from Split and Floating windows in that they can't
	// be in focus and can only receive mouse events.
	Bar(BarConfig, tui.Handler) error

	// Tab creates a new tab with h and returns a handle that can be
	// used with the rest of methods that take a browser.Handler.
	// URI is used to uniquely identify a tab and name is used as a label
	// to display it in the tab bar.
	Tab(uri workspaceapi.URI, icon rune, name string, h Handler) (Handler, error)

	// SetWindowContent sets the content of the given window to the given handler.
	SetWindowContent(Window, Handler) error

	// Close closes the given window.
	CloseWindow(Window) error

	// SetTabStatus reports what the program behind the tab identified by
	// uri is doing. The report is attributed to the calling extension
	// and replaces the record status.ID addresses. TabDone and TabError
	// clear once the user sees them; every record is dropped when the
	// tab closes. This method is idempotent.
	SetTabStatus(uri workspaceapi.URI, status TabStatus) error
}

// TabState is what the program behind a tab is doing.
type TabState uint8

const (
	// TabIdle is at rest, waiting for the user's next instruction.
	TabIdle TabState = iota
	// TabWorking is running. May carry progress.
	TabWorking
	// TabDone finished a piece of work the user has not seen yet.
	TabDone
	// TabBlocked cannot continue until the user does something.
	TabBlocked
	// TabError failed and stopped.
	TabError
	// TabClear removes the record and those beneath it, or every record
	// of the tab when TabStatus.ID is empty.
	TabClear
)

// TabBlockedKind says what a TabBlocked program is waiting for.
type TabBlockedKind uint8

const (
	// TabKindNone is unspecified.
	TabKindNone TabBlockedKind = iota
	// TabKindPermission waits for approval to do something.
	TabKindPermission
	// TabKindQuestion waits for the user to type an answer.
	TabKindQuestion
	// TabKindAuth waits for a login, token, or credential.
	TabKindAuth
)

// TabStatus is a program status report for a tab.
type TabStatus struct {
	// ID addresses one of the tab's records; empty is the root. Nested
	// records are "/"-separated segments of [A-Za-z0-9_.+-], at most
	// 32 bytes each, 8 levels and 128 bytes in all.
	ID    string
	State TabState
	// Kind is only meaningful with TabBlocked.
	Kind TabBlockedKind
	// Progress is a percentage from 0 to 100, or -1 when indeterminate.
	// Only meaningful with TabWorking and TabBlocked.
	Progress int
	// Title labels the record and may change with every report. At
	// most 192 bytes.
	Title string
	// Message is told to the user when it changes, so report it once
	// per event. At most 2048 bytes.
	Message string
}

// FloatingConfig abstracts configuration for
// creating floating windows.
type FloatingConfig struct {
	// Sets the alignment of the window.
	component.Alignment
	// Offset is to be applied to the position of the window
	// after alignment has been determined.
	Offset term.Coordinates
	// NoWindowBar keeps the plain window frame instead of the window
	// bar when the window manager decorates floating windows with one.
	NoWindowBar bool
	// Title is rendered on the window bar.
	Title string
	// MinPadding is the least padding between the window's frame line
	// and its content. A larger padding set by the theme wins. When the
	// window manager draws no frames, the content is inset by it
	// instead.
	MinPadding component.Padding
}

// PromptConfig is a prompt that a Prompter opens.
type PromptConfig struct {
	// Message is the question, in markdown. It must not be empty.
	Message string
	// Options are the answers the user picks from. There must be at
	// least one.
	Options []string
	// Fields are questions the user answers by typing, rendered in
	// order between the message and the options. Their answers go to a
	// handler.AnswerHandler with the option picked.
	Fields []Field
	// Bindings are the keys that pick each option: as many as Options,
	// or none.
	Bindings []term.KeyComb
	// MaxWidth, when not zero, sizes the message to its widest line, but
	// no wider than MaxWidth cells, where it wraps; it suits messages
	// whose lines read badly wrapped, such as code. Zero leaves the size
	// to the host, which wraps the message to its own proportions.
	MaxWidth int
}

// Field is a question the user answers by typing.
type Field struct {
	// Question labels the answer. Left empty, the field has no label,
	// for a Message that asks the question itself.
	Question string
	// Answer is the text the field starts with, which the user edits.
	Answer string
	// Secret hides the answer as typed; it is never shown, copied or
	// logged.
	Secret bool
	// Mandatory keeps any option from being picked while the answer is
	// empty or blank. It never keeps the prompt from being dismissed.
	Mandatory bool
	// Placeholder hints at the expected answer while the answer is
	// empty; it is never the answer.
	Placeholder string
}

// Validate returns the error a Prompter fails with for cfg.
func (cfg PromptConfig) Validate() error {
	switch {
	case cfg.Message == "":
		return errors.New("prompt has no message")
	case len(cfg.Options) == 0:
		return errors.New("prompt has no options")
	case len(cfg.Bindings) != 0 && len(cfg.Bindings) != len(cfg.Options):
		return errors.New("prompt has a different number of bindings and options")
	case cfg.MaxWidth < 0:
		return errors.New("prompt has a negative max width")
	}
	return nil
}

// Prompter opens a floating window and presents a question to the user with some
// pre-defined answers. It's a shorthand for creating a floating window via Floating
// and installing a handler.Prompt, with the browser's default configuration
// for prompts. A handler that implements handler.AnswerHandler gets OnAnswer
// in place of OnSelect, with the answers to cfg.Fields. A host that cannot
// render Fields fails with an error that wraps errors.ErrUnsupported.
type Prompter interface {
	Prompt(cfg PromptConfig, h handler.PromptHandler) (Window, error)
}

// NotificationLevel determines the severity of the notification.
type NotificationLevel uint8

const (
	// LevelError signals an unexpected error.
	LevelError NotificationLevel = iota
	// LevelWarn signals an expected error.
	LevelWarn
	// LevelInfo signals an informational message.
	LevelInfo
	// LevelSuccess signals a message of success.
	LevelSuccess
)

// Notifications is the interface that wraps methods to display
// messages to the user.
type Notifications interface {
	// Notify delivers the given message to the user, as a notification.
	Notify(level NotificationLevel, msg string, args ...any) (string, error)

	// NotifyOnce delivers the given notification once, and never again. A notification
	// is identified as the hash of the final message (with arguments).
	NotifyOnce(level NotificationLevel, msg string, args ...any) (string, error)

	// UpdateNotificationProgress updates the progress of a notification,
	// overriding the default timing and progress bar settings.
	//
	// After calling this once, caller is responsible for updating it
	// until progress == total.
	//
	// It's expected for progress to be smaller than or equal than total,
	// and total must never be 0. An error is returned if any of these conditions
	// are not met.
	//
	// The message argument can be empty, in which case the previous message
	// is used.
	UpdateNotificationProgress(id, message string, progress, total int64) error
}

// ResourceOpener is the interface that wraps the methods Open and Show.
type ResourceOpener interface {
	// Open opens the file with the given uri as a tab, using the underlying
	// workspaceapi.FileSystem, but doesn't switch the focus of the current
	// window in focus to it. That can be accomplished via WindowManager.SetWindowContent.
	Open(resource workspaceapi.URI) (Handler, error)

	// Show shows the resource as read-only to the user. The user configures how these are
	// shown, so the content might or might not end up in a tab.
	Show(resource workspaceapi.URI) error
}

// EventPublisher is the interface that wraps the method Interrupt.
type EventPublisher interface {
	// Interrupt will publish an interrupt event, which will force
	// redrawing all components in the terminal.
	Interrupt(context.Context) error

	// PublishEventNone will publish an EventNone event, which will force
	// calling Handle on the component currently in focus.
	//
	// There's no guarantee that caller will be the tui.Handler that will
	// receive this event.
	PublishEventNone() error
}

// Browser is an interface that groups methods to manipulate
// the user interface of a browser.
type Browser interface {
	WindowManager
	EventPublisher
	ResourceOpener
	Notifications
	io.Closer
}
