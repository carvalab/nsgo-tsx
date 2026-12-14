package tsx_test

import (
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo-tsx/pkg/tsx"
)

// base's and ui's emoji pickers and swipe rows mount, and their events and
// enums are declared cleanly.
func TestEmojiPickersAndSwipeActionsFromTSX(t *testing.T) {
	app := run(t, `import { mount, signal, Text, View } from "nsgo";
import { EmojiPicker, SwipeActions } from "nsgo/base";
import { EmojiPicker as UIEmojiPicker, SwipeActions as UISwipeActions } from "nsgo/ui";
function App() {
	const query = signal(""), picked = signal("none");
	return <View>
		<EmojiPicker testID="base-picker" skinTone="default" categories={["smileys", "people"]} onQueryChange={({ query }) => query && picked.set(query)} onSelect={({ emoji }) => picked.set(emoji.emoji)} />
		<UIEmojiPicker testID="ui-picker" skinTone="default" showCategories={false} showSkinTone={false} onSelect={({ emoji }) => picked.set(emoji.name)} />
		<SwipeActions testID="base-swipe" open="closed" trailing={[{ label: "Delete", role: "destructive" }]}><Text>base row</Text></SwipeActions>
		<UISwipeActions testID="ui-swipe" open="closed" trailing={[{ label: "Delete", variant: "danger" }]}><Text>ui row</Text></UISwipeActions>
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
	decls := tsx.Declarations()
	baseDecls := decls["types/nsgo/base.d.ts"]
	for _, want := range []string{
		"export type EmojiCategory =",
		"export type EmojiSkinTone =",
		"export type SwipeSide =",
		"export type SwipeActionRole =",
		"export type Presentation =",
		"onQueryChange?: (e: { query: string }) => void",
		"onCategoryChange?: (e: { category: EmojiCategory }) => void",
		"onSkinToneChange?: (e: { tone: EmojiSkinTone }) => void",
		"onSelect?: (e: { emoji: Emoji }) => void",
		"onHighlightChange?: (e: { emoji: Emoji | null }) => void",
		"onOpenChange?: (e: { side: SwipeSide }) => void",
		"showCategories?: boolean",
		"showSkinTone?: boolean",
		"role?: SwipeActionRole",
		"menuPresentation?: Presentation",
	} {
		if !strings.Contains(baseDecls, want) {
			t.Errorf("no %q in nsgo/base's declarations", want)
		}
	}
	uiDecls := decls["types/nsgo/ui.d.ts"]
	for _, want := range []string{
		"export type SwipeActionVariant =",
		"export type FormRowVariant =",
		"export type SidebarButtonVariant =",
		"variant?: SwipeActionVariant",
		"variant?: FormRowVariant",
		"variant?: SidebarButtonVariant",
		"showCategories?: boolean",
		"showSkinTone?: boolean",
		"onCategoryChange?: (e: { category: EmojiCategory }) => void",
		"onSkinToneChange?: (e: { tone: EmojiSkinTone }) => void",
		"onOpenChange?: (e: { side: SwipeSide }) => void",
	} {
		if !strings.Contains(uiDecls, want) {
			t.Errorf("no %q in nsgo/ui's declarations", want)
		}
	}
}

// ui's forms, its sidebar button and its stacking views mount, and presses and
// input reach Go.
func TestFormControlsFromTSX(t *testing.T) {
	app := run(t, `import { mount, signal, Text, View } from "nsgo";
import { FormSection, FormRow, FormField, HStack, Wrap, SidebarButton, SettingsDialog } from "nsgo/ui";
function App() {
	const rows = signal(0), buttons = signal(0), open = signal(true), name = signal("");
	return <View>
		<HStack gap={4}>
			<Wrap><Text>wrapped</Text></Wrap>
		</HStack>
		<FormSection title="General">
			<FormRow testID="row" title="Volume" detail="Loud" variant="accent" onPress={() => rows.set(rows() + 1)} />
			<FormRow testID="row-check" title="On" role="checkbox" checked={false} />
			<FormField testID="field" title="Name" placeholder="Alice" value={name()} onChange={({ value }) => name.set(value)} />
		</FormSection>
		<SidebarButton testID="side" text="Search" variant="field" onPress={() => buttons.set(buttons() + 1)} />
		<SettingsDialog testID="settings" open={open()} onOpenChange={({ open: o }) => open.set(o)} content={() => <Text>settings body</Text>} />
		<Text>{() => rows() + " " + buttons() + " " + name()}</Text>
	</View>;
}
mount(App);`)
	if !app.Exists("text:wrapped") || !app.Exists("text:settings body") {
		t.Fatalf("texts %q", app.Texts())
	}
	app.Press("id:row")
	app.Press("id:side")
	app.Type("label:Name", "Bob")
	if !app.Exists("text:1 1 Bob") {
		t.Errorf("after the presses and input %q", app.Texts())
	}
	uiDecls := tsx.Declarations()["types/nsgo/ui.d.ts"]
	if strings.Contains(uiDecls, "export interface CoreInput") {
		t.Error("nsgo/ui declarations leaked CoreInput")
	}
}

// A FloatingWindow mounts with its header and children, without exposing the
// Go-only FloatingWindowHandle.
func TestFloatingWindowFromTSX(t *testing.T) {
	app := run(t, `import { mount, Text } from "nsgo";
import { FloatingWindow } from "nsgo/base";
function App() {
	return <FloatingWindow testID="window" panActivation={{ activeOffsetX: 4 }} header={<Text>title</Text>}>
		<Text>inside</Text>
	</FloatingWindow>;
}
mount(App);`)
	if !app.Exists("id:window") || !app.Exists("text:title") || !app.Exists("text:inside") {
		t.Errorf("texts %q", app.Texts())
	}
	baseDecls := tsx.Declarations()["types/nsgo/base.d.ts"]
	for _, unwanted := range []string{"FloatingWindowHandle", "CorePanEvent"} {
		if strings.Contains(baseDecls, unwanted) {
			t.Errorf("nsgo/base declarations leaked %s", unwanted)
		}
	}
	if !strings.Contains(baseDecls, "activeOffsetX?: number") {
		t.Error("PanActivation.activeOffsetX should be optional in nsgo/base declarations")
	}
}
