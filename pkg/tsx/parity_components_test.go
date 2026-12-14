package tsx_test

import (
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo-tsx/pkg/tsx"
)

// base's and ui's emoji pickers and swipe rows mount, and their events are
// declared with the fields they pass.
func TestEmojiPickersAndSwipeActionsFromTSX(t *testing.T) {
	app := run(t, `import { mount, signal, Text, View } from "nsgo";
import { EmojiPicker, SwipeActions } from "nsgo/base";
import { EmojiPicker as UIEmojiPicker, SwipeActions as UISwipeActions } from "nsgo/ui";
function App() {
	const query = signal(""), picked = signal("none");
	return <View>
		<EmojiPicker testID="base-picker" onQueryChange={({ query }) => query && picked.set(query)} onSelect={({ emoji }) => picked.set(emoji.emoji)} />
		<UIEmojiPicker testID="ui-picker" onSelect={({ emoji }) => picked.set(emoji.name)} />
		<SwipeActions testID="base-swipe" trailing={[{ label: "Delete" }]}><Text>base row</Text></SwipeActions>
		<UISwipeActions testID="ui-swipe" trailing={[{ label: "Delete" }]}><Text>ui row</Text></UISwipeActions>
		<Text>{() => query() + " " + picked()}</Text>
	</View>;
}
mount(App);`)
	for _, id := range []string{"base-picker", "ui-picker"} {
		if !app.Exists("id:" + id) {
			t.Errorf("no %s among the app's nodes", id)
		}
	}
	// The row shows its children, and the actions it reveals.
	for _, want := range []string{"base row", "ui row", "Delete"} {
		if !app.Exists("text:" + want) {
			t.Errorf("no %q among %q", want, app.Texts())
		}
	}
	decls := tsx.Declarations()["types/nsgo/base.d.ts"]
	for _, want := range []string{
		"onQueryChange?: (e: { query: string }) => void",
		"onCategoryChange?: (e: { category: number }) => void",
		"onSkinToneChange?: (e: { tone: number }) => void",
		"onSelect?: (e: { emoji: Emoji }) => void",
		"onHighlightChange?: (e: { emoji: Emoji | null }) => void",
		"onOpenChange?: (e: { side: number }) => void",
	} {
		if !strings.Contains(decls, want) {
			t.Errorf("no %q in nsgo/base's declarations", want)
		}
	}
}

// ui's forms, its sidebar button and its stacking views mount, and a press
// reaches Go.
func TestFormControlsFromTSX(t *testing.T) {
	app := run(t, `import { mount, signal, Text, View } from "nsgo";
import { FormSection, FormRow, FormField, HStack, Wrap, SidebarButton, SettingsDialog } from "nsgo/ui";
function App() {
	const rows = signal(0), buttons = signal(0), open = signal(true);
	return <View>
		<HStack gap={4}>
			<Wrap><Text>wrapped</Text></Wrap>
		</HStack>
		<FormSection title="General">
			<FormRow testID="row" title="Volume" detail="Loud" onPress={() => rows.set(rows() + 1)} />
			<FormRow testID="row-check" title="On" role="checkbox" checked={false} />
			<FormField testID="field" title="Name" />
		</FormSection>
		<SidebarButton testID="side" text="Search" onPress={() => buttons.set(buttons() + 1)} />
		<SettingsDialog testID="settings" open={open()} onOpenChange={({ open: o }) => open.set(o)} content={() => <Text>settings body</Text>} />
		<Text>{() => rows() + " " + buttons()}</Text>
	</View>;
}
mount(App);`)
	if !app.Exists("text:wrapped") || !app.Exists("text:settings body") {
		t.Fatalf("texts %q", app.Texts())
	}
	app.Press("id:row")
	app.Press("id:side")
	if !app.Exists("text:1 1") {
		t.Errorf("after the presses %q", app.Texts())
	}
}

// A FloatingWindow mounts with its header and children.
func TestFloatingWindowFromTSX(t *testing.T) {
	app := run(t, `import { mount, Text } from "nsgo";
import { FloatingWindow } from "nsgo/base";
function App() {
	return <FloatingWindow testID="window" header={<Text>title</Text>}>
		<Text>inside</Text>
	</FloatingWindow>;
}
mount(App);`)
	if !app.Exists("id:window") || !app.Exists("text:title") || !app.Exists("text:inside") {
		t.Errorf("texts %q", app.Texts())
	}
}
