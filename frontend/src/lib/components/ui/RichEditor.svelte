<script lang="ts">
    import { Editor } from '@tiptap/core'
    import StarterKit from '@tiptap/starter-kit'
    import TextAlign from '@tiptap/extension-text-align'
    import { Details, DetailsContent, DetailsSummary } from '@tiptap/extension-details'
    import Image from '@tiptap/extension-image'
    import { untrack } from 'svelte'
    import type { Component, Snippet } from 'svelte'

    import TextLeftIcon from '@iconify-svelte/bi/components/t/text-left.svelte'
    import TextCenterIcon from '@iconify-svelte/bi/components/t/text-center.svelte'
    import TextRightIcon from '@iconify-svelte/bi/components/t/text-right.svelte'
    import TextJustifyIcon from '@iconify-svelte/bi/components/j/justify.svelte'
    import BulletListIcon from '@iconify-svelte/bi/components/l/list-task.svelte'
    import OrderedListIcon from '@iconify-svelte/bi/components/l/list-ol.svelte'
    import BlockquoteIcon from '@iconify-svelte/bi/components/b/blockquote-left.svelte'
    import BookIcon from '@iconify-svelte/bi/components/b/book.svelte'

    let {
      value = $bindable(''),
      disabled = false,
      children,
      classes = '',
      ariaLabel,
    }: {
      value?: string,
      disabled?: boolean,
      children?: Snippet<[Snippet]>,
      classes?: string,
      // Accessible name for the editing area. A <label> can't point at a
      // contenteditable, so forms should pass their label text here instead.
      ariaLabel?: string
    } = $props()

    let editor = $state<Editor | null>(null)
    let element = $state<HTMLDivElement>()

    // ─── Toolbar definition ──────────────────────────────────────────────
    // Each button is described once here instead of being copy-pasted in the
    // markup. To add a button, add an entry; the markup below loops over these.
    //   run    → what the click does
    //   can    → whether the button is enabled (a dry run, nothing changes)
    //   active → whether the button shows as pressed
    type Tool = {
      key: string
      title: string
      label?: string          // text shown on the button (if no icon)
      labelClass?: string     // e.g. 'font-bold' for the "B" button
      icon?: Component<any>
      compact?: boolean       // narrower padding, as before for headings & lists
      run: (e: Editor) => boolean
      can: (e: Editor) => boolean
      active: (e: Editor) => boolean
    }

    // Groups are separated by a divider in the toolbar.
    const toolGroups: Tool[][] = [
      [
        { key: 'bold', title: 'Bold (Ctrl+B)', label: 'B', labelClass: 'font-bold',
          run: e => e.chain().focus().toggleBold().run(), can: e => e.can().toggleBold(), active: e => e.isActive('bold') },
        { key: 'italic', title: 'Italic (Ctrl+I)', label: 'I', labelClass: 'italic',
          run: e => e.chain().focus().toggleItalic().run(), can: e => e.can().toggleItalic(), active: e => e.isActive('italic') },
        { key: 'underline', title: 'Underline (Ctrl+U)', label: 'U', labelClass: 'underline',
          run: e => e.chain().focus().toggleUnderline().run(), can: e => e.can().toggleUnderline(), active: e => e.isActive('underline') },
        { key: 'strike', title: 'Strikethrough (Ctrl+Shift+S)', label: 'abc', labelClass: 'line-through',
          run: e => e.chain().focus().toggleStrike().run(), can: e => e.can().toggleStrike(), active: e => e.isActive('strike') },
      ],
      [
        { key: 'left', title: 'Align left (Ctrl+Shift+L)', icon: TextLeftIcon,
          run: e => e.chain().focus().setTextAlign('left').run(), can: e => e.can().setTextAlign('left'), active: e => e.isActive({ textAlign: 'left' }) },
        { key: 'center', title: 'Align center (Ctrl+Shift+E)', icon: TextCenterIcon,
          run: e => e.chain().focus().setTextAlign('center').run(), can: e => e.can().setTextAlign('center'), active: e => e.isActive({ textAlign: 'center' }) },
        { key: 'right', title: 'Align right (Ctrl+Shift+R)', icon: TextRightIcon,
          run: e => e.chain().focus().setTextAlign('right').run(), can: e => e.can().setTextAlign('right'), active: e => e.isActive({ textAlign: 'right' }) },
        { key: 'justify', title: 'Justify (Ctrl+Shift+J)', icon: TextJustifyIcon,
          run: e => e.chain().focus().setTextAlign('justify').run(), can: e => e.can().setTextAlign('justify'), active: e => e.isActive({ textAlign: 'justify' }) },
      ],
      [
        { key: 'h1', title: 'Heading 1 (Ctrl+Alt+1)', label: 'h1', compact: true,
          run: e => e.chain().focus().toggleHeading({ level: 1 }).run(), can: e => e.can().toggleHeading({ level: 1 }), active: e => e.isActive('heading', { level: 1 }) },
        { key: 'h2', title: 'Heading 2 (Ctrl+Alt+2)', label: 'h2', compact: true,
          run: e => e.chain().focus().toggleHeading({ level: 2 }).run(), can: e => e.can().toggleHeading({ level: 2 }), active: e => e.isActive('heading', { level: 2 }) },
        { key: 'h3', title: 'Heading 3 (Ctrl+Alt+3)', label: 'h3', compact: true,
          run: e => e.chain().focus().toggleHeading({ level: 3 }).run(), can: e => e.can().toggleHeading({ level: 3 }), active: e => e.isActive('heading', { level: 3 }) },
      ],
      [
        { key: 'bulletList', title: 'Bullet list (Ctrl+Shift+8)', icon: BulletListIcon, compact: true,
          run: e => e.chain().focus().toggleBulletList().run(), can: e => e.can().toggleBulletList(), active: e => e.isActive('bulletList') },
        { key: 'orderedList', title: 'Numbered list (Ctrl+Shift+7)', icon: OrderedListIcon, compact: true,
          run: e => e.chain().focus().toggleOrderedList().run(), can: e => e.can().toggleOrderedList(), active: e => e.isActive('orderedList') },
        { key: 'blockquote', title: 'Quote (Ctrl+Shift+B)', icon: BlockquoteIcon, compact: true,
          run: e => e.chain().focus().toggleBlockquote().run(), can: e => e.can().toggleBlockquote(), active: e => e.isActive('blockquote') },
        // Details has no toggle command in TipTap, only set/unset, so pick one
        // depending on whether the cursor is already inside a Details block.
        // unsetDetails() keeps the text: the summary becomes a normal paragraph.
        { key: 'details', title: 'Collapsible section', icon: BookIcon, compact: true,
          run: e => e.isActive('details') ? e.chain().focus().unsetDetails().run() : e.chain().focus().setDetails().run(),
          can: e => e.isActive('details') ? e.can().unsetDetails() : e.can().setDetails(),
          active: e => e.isActive('details') },
      ],
    ]
    const allTools = toolGroups.flat()

    // ─── Toolbar state, computed once per editor transaction ─────────────
    // Before: every keystroke bumped a counter and each of the 15 buttons
    // re-ran can() + isActive() up to 3 times from the markup.
    // Now: one pass here per transaction; the markup only reads the results.
    let toolState = $state<Record<string, { active: boolean, enabled: boolean }>>({})

    function refreshToolbar(e: Editor) {
      toolState = Object.fromEntries(
        allTools.map(t => [t.key, { active: t.active(e), enabled: t.can(e) }])
      )
    }

    // ─── Editor lifecycle ────────────────────────────────────────────────
    // Read-only mode (disabled) no longer creates a TipTap editor at all: the
    // saved HTML is shown directly (see `readBody` below), which is much
    // lighter for the readers.
    //
    // This is an $effect rather than onMount so it also copes with `disabled`
    // changing at runtime: when `element` appears (editable mode) the editor
    // is created, and when it goes away the cleanup destroys it.
    $effect(() => {
      const el = element
      if (disabled || !el) return

      // untrack: creating the editor must not subscribe this effect to
      // `value` or `ariaLabel`, or every keystroke would rebuild the editor.
      const instance = untrack(() => new Editor({
        element: el,
        extensions: [
          StarterKit.configure({
            blockquote: {
              HTMLAttributes: {
                class: 'fantasy-border fantasy-border-brown',
              }
            }
          }),
          Details.configure({
            HTMLAttributes: {
              class: 'fantasy-details fantasy-border fantasy-border-brown',
            }
          }),
          DetailsSummary,
          DetailsContent,
          TextAlign.configure({
            types: ['heading', 'paragraph']
          }),
          // No toolbar button inserts images yet. Kept registered on purpose:
          // without it, any <img> already saved in a text would be stripped
          // the next time that text is edited.
          Image
        ],
        content: value,
        editorProps: {
          attributes: ariaLabel ? { 'aria-label': ariaLabel } : {},
        },
        // onTransaction covers typing, formatting and cursor moves, so it's
        // the only place the toolbar needs refreshing.
        onTransaction: ({ editor: e }) => refreshToolbar(e),
        onUpdate: ({ editor: e }) => {
          // An empty TipTap document serialises to "<p></p>": store '' instead,
          // so "is this field filled in?" checks keep working.
          const html = e.isEmpty ? '' : e.getHTML()
          if (html !== value) {
            value = html
          }
        },
      }))

      editor = instance
      refreshToolbar(instance)

      return () => {
        instance.destroy()
        editor = null
      }
    })

    // Parent → editor sync: when `value` is changed from outside (e.g. the form
    // finished loading a character), push it into the editor.
    $effect(() => {
      const currentValue = value

      untrack(() => {
        if (!editor) return
        const editorValue = editor.isEmpty ? '' : editor.getHTML()
        if (currentValue !== editorValue) {
          // emitUpdate: false → don't fire onUpdate, which would write `value`
          // straight back. (TipTap 3 takes an options object here; the old
          // `setContent(x, false)` form silently kept emitting.)
          editor.commands.setContent(currentValue, { emitUpdate: false })
        }
      })
    })
</script>

{#if editor && !disabled}
    <div class="relative mb-1 text-left tool-bar rounded-lg z-10">
        <div class="iron-nail nail-tl"></div>
        <div class="iron-nail nail-tr"></div>
        <div class="iron-nail nail-bl"></div>
        <div class="iron-nail nail-br"></div>

        {#each toolGroups as group, groupIndex}
            {#if groupIndex > 0}
                <div class="tool-divider"></div>
            {/if}

            {#each group as tool (tool.key)}
                {@const status = toolState[tool.key]}
                <!-- aria-pressed tells screen readers the button is a toggle and
                     whether it's on; title alone isn't read reliably. -->
                <button
                    type="button"
                    title={tool.title}
                    aria-label={tool.title}
                    aria-pressed={status?.active ?? false}
                    onclick={() => editor && tool.run(editor)}
                    disabled={!status?.enabled}
                    class="tool-btn text-sm {tool.compact ? 'px-1' : ''}"
                    class:is-active={status?.active}
                >
                    <span class="inline-block transition-transform duration-100 {tool.icon ? 'translate-y-0.75' : ''} {tool.labelClass ?? ''} {status?.active ? 'translate-y-[1px]' : ''}">
                        {#if tool.icon}
                            <tool.icon height="1em" />
                        {:else}
                            {tool.label}
                        {/if}
                    </span>
                </button>
            {/each}
        {/each}
    </div>
{/if}

{#snippet editorBody()}
    <div bind:this={element} class="h-full overflow-y-auto prose prose-invert text-lg pt-2"></div>
{/snippet}

{#snippet readBody()}
    <!-- Read-only: the saved HTML is inserted as-is. The `ProseMirror` class is
         added so the same heading/list/quote styles below apply.
         SECURITY: {@html} doesn't sanitise. Fine while all content is written
         locally by you; if content ever comes from elsewhere (external SQL,
         imported worlds), sanitise it first, e.g. with DOMPurify. -->
    <div class="ProseMirror h-full prose prose-invert text-lg pt-2">{@html value}</div>
{/snippet}

<!-- The click handler only forwards focus into the editor (so clicking the empty
     space below the text works); keyboard users reach the editor directly with
     Tab, so this wrapper doesn't need keyboard handling of its own. -->
<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
<div
    class={`px-5 parchment-base ${!disabled ? 'min-h-96 max-h-96 flex flex-col overflow-hidden cursor-text text-left' : classes}`}
    onclick={() => !disabled && editor?.chain().focus().run()}
>
    {#if children}
        {@render children(disabled ? readBody : editorBody)}
    {:else if disabled}
        {@render readBody()}
    {:else}
        {@render editorBody()}
    {/if}
</div>

<style>
  :global(.ProseMirror:focus) {
      outline: none;
  }

  :global(.ProseMirror) {
      outline: none;
  }

  :global(.ProseMirror h1) {
      font-size: 2.35rem;
  }

  :global(.ProseMirror h2) {
      font-size: 1.85rem;
  }

  :global(.ProseMirror h3) {
      font-size: 1.45rem;
  }

  :global(.ProseMirror ol), :global(.ProseMirror ul) {
      padding-left: 1.5rem;
      margin-bottom: 0.75rem;
  }

  :global(.ProseMirror ol) {
      list-style-type: decimal;
  }

  :global(.ProseMirror ul) {
      list-style-type: square;
  }

  :global(.ProseMirror ul li::marker) {
      color: #422419;
  }

  :global(.ProseMirror blockquote) {
      position: relative;
      padding: 0.85rem 1rem 0.85rem 1.50rem;

      /* Background & Inset Shadow (Matches fantasy frame inner aesthetic) */
      background: transparent;
      border: none;
      box-shadow: none;

      /* Delegate fill color to the fantasy border inlay */
      --inlay-bg: rgba(30, 22, 16, 0.5);

      /* Metallic Accent Bar on Left */
      border-left: 5px solid #e6c06f;
      border-radius: 0.25rem 0 0 0.25rem;

      /* Typography */
      font-style: italic;
      color: #d8c29d;
  }

  :global(.ProseMirror blockquote p) {
      margin: 0;
      line-height: 1.6;
  }

  /* Watermark Opening Quote */
  :global(.ProseMirror blockquote::before) {
      content: '“';
      position: absolute;
      font-family: serif;
      font-size: 3rem;
      line-height: 1;
      color: rgba(230, 192, 111, 0.2);
      pointer-events: none;
  }

  /* ─── Details, inside the editor ─────────────────────────────────────
     While editing, TipTap draws a Details block as <div class="fantasy-details">
     with its own toggle <button>. */
  :global(.ProseMirror div.fantasy-details) {
      display: flex;
      align-items: flex-start;
      gap: 0.5rem;
      margin: 1rem 0;
      padding: 0.75rem 1rem;
      /* Make container transparent to stop rectangle bleeding */
      background: transparent;
      border: none;
      box-shadow: none;

      /* Delegate fill color to the fantasy border inlay */
      --inlay-bg: rgba(30, 22, 16, 0.5);
  }

  /* Built-in Expand/Collapse Button */
  :global(.ProseMirror div.fantasy-details > button) {
      background: transparent;
      border: none;
      color: #e6c06f;
      cursor: pointer;
      padding: 0;
      margin-top: 0.2rem;
      font-size: 0.75rem;
      line-height: 1;

      transition: transform 0.2s cubic-bezier(0.4, 0, 0.2, 1), color 0.2s ease;
  }

  /* Add a glyph since the button icon is empty */
  :global(.ProseMirror div.fantasy-details > button::before) {
      content: '▶';
      display: inline-block;
  }

  :global(.ProseMirror div.fantasy-details > button:hover) {
      color: #fff0c2;
  }

  /* Main Text Wrapper */
  :global(.ProseMirror div.fantasy-details > div) {
      flex: 1;
      display: flex;
      flex-direction: column;
  }

  /* Summary / Header Line (shared by editor and reader) */
  :global(.ProseMirror .fantasy-details summary) {
      font-family: serif;
      font-weight: 700;
      color: #e6c06f;
      outline: none;
      cursor: pointer;
      list-style: none;
  }

  /* Collapsible Body (camelCase attribute match, shared by editor and reader) */
  :global(.ProseMirror div[data-type="detailsContent"]) {
      margin-top: 0.5rem;
      padding-top: 0.5rem;
      border-top: 1px dashed rgba(230, 192, 111, 0.25);
      color: #d8c29d;
  }

  :global(.ProseMirror div.fantasy-details.is-open > button),
  :global(.ProseMirror div.fantasy-details:has(div[data-type="detailsContent"]:not([hidden])) > button) {
      transform: rotate(90deg);
      color: #ffd700;
  }

  /* ─── Details, in read-only mode ─────────────────────────────────────
     The saved HTML uses a real <details><summary> element instead, which the
     browser folds/unfolds by itself (no JavaScript). These rules make it look
     like the editor version: same ▶ glyph, rotated when open. */
  :global(.ProseMirror details.fantasy-details) {
      margin: 1rem 0;
      padding: 0.75rem 1rem;
      --inlay-bg: rgba(30, 22, 16, 0.5);
  }

  /* Hide the browser's own triangle. ::-webkit-details-marker matters here:
     Wails uses WebKitGTK on Linux and WebKit on macOS. */
  :global(.ProseMirror details.fantasy-details > summary::-webkit-details-marker) {
      display: none;
  }

  :global(.ProseMirror details.fantasy-details > summary::before) {
      content: '▶';
      display: inline-block;
      margin-right: 0.5rem;
      font-size: 0.75rem;
      transition: transform 0.2s cubic-bezier(0.4, 0, 0.2, 1), color 0.2s ease;
  }

  :global(.ProseMirror details.fantasy-details[open] > summary::before) {
      transform: rotate(90deg);
      color: #ffd700;
  }
</style>
