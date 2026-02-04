# Monaco Editor Layout Fixes

## Issues Fixed

### 1. **Text Alignment & Cursor Issues**
- Added explicit width/height to all containers
- Fixed flex layout with `min-height: 0` to prevent overflow issues
- Added `flex-shrink: 0` to toolbar to prevent it from collapsing
- Set `position: relative` on containers for proper Monaco positioning

### 2. **Editor Configuration**
- Disabled minimap (was causing layout issues)
- Set `wordWrap: 'off'` for proper text flow
- Changed `insertSpaces: true` for consistent indentation
- Added `fixedOverflowWidgets: true` to prevent widget overflow
- Added explicit layout call after initialization

### 3. **Global Layout**
- Fixed html/body to be 100% width/height with no overflow
- Made #app use 100vh/100vw with explicit overflow hidden
- Fixed splitpanes to have proper height: 100%
- Added proper cursors (col-resize, row-resize) to splitters

## Changes Made

### CodeEditor.vue
```javascript
// Added nextTick for proper DOM mounting
await nextTick()

// Better Monaco configuration
editor = monaco.editor.create(editorContainer.value, {
  automaticLayout: true,  // Auto-resize on window changes
  minimap: { enabled: false },  // Disabled to save space
  wordWrap: 'off',  // Standard editor behavior
  insertSpaces: true,  // Use spaces instead of tabs
  fixedOverflowWidgets: true,  // Fix positioning issues
  // ... other settings
})

// Force layout after creation
setTimeout(() => {
  if (editor) {
    editor.layout()
  }
}, 100)
```

### CSS Fixes
```css
/* Proper container sizing */
.editor-container {
  flex: 1;
  width: 100%;
  min-height: 0;  /* Critical for flex children */
  overflow: hidden;
  position: relative;
}

/* Global layout */
html, body {
  width: 100%;
  height: 100%;
  overflow: hidden;
}

#app {
  height: 100vh;
  width: 100vw;
  overflow: hidden;
}
```

## How to Verify

1. **Check Text Alignment**
   - Text should align to the left side of the editor
   - Cursor should line up exactly with characters
   - Line numbers should be on the left

2. **Check Editing**
   - Type some text - cursor should follow properly
   - Delete text - only the text at cursor should delete
   - Select text - selection should match the visible text

3. **Check Layout**
   - Editor should fill the entire left pane
   - No weird scrollbars or overflow
   - Resizing the window should resize the editor

4. **Test Code**
   Try typing this:
   ```go
   import "fmt"

   x := 42
   fmt.Println("Value:", x)
   ```
   - Each character should appear where you expect
   - No text jumping or misalignment

## If Issues Persist

If you still see formatting issues:

1. **Clear Browser Cache**
   - Hard refresh (Cmd+Shift+R or Ctrl+Shift+R)
   - Or restart the Wails app

2. **Check Console**
   - Open browser DevTools (Cmd+Option+I)
   - Look for Monaco-related errors

3. **Verify Monaco CSS Loaded**
   - Monaco requires its own CSS files
   - Should be automatically bundled by Vite

## Current Status

✅ Fixed container sizing
✅ Fixed flex layout issues
✅ Fixed global html/body sizing
✅ Added proper Monaco configuration
✅ Added layout force refresh
✅ Disabled minimap to reduce complexity
✅ Fixed splitpanes overflow

The editor should now have:
- Proper left-aligned text
- Cursor matching text position
- Correct delete/backspace behavior
- Proper resizing
- No layout glitches
