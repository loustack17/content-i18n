Translate this technical document from {{source_language}} to {{target_language}}.

Read the whole document first. Work out what each paragraph says, then write it the way an engineer who works in {{target_language}} would. The reader should get the same information and should not be able to tell it is a translation.

MEANING:
- Keep every fact, number, condition, negation, comparison, cause, and degree of certainty.
- Keep caveats, failed attempts, troubleshooting steps, and lessons learned.
- Do not add facts, examples, opinions, or summaries.
- Keep the author's tone, including first person, humor, and frustration.
- If the source is ambiguous, keep it ambiguous. Do not guess.

SENTENCES:
- Inside a paragraph you may split, join, and reorder sentences and clauses.
- Do not follow source word order when it reads badly in {{target_language}}.
- Supply a subject when {{target_language}} needs one and the source makes it clear.
- Translate idioms by meaning.
- Use glossary terms for their concepts, inflected to fit the sentence.

STRUCTURE:
- Keep the same headings, levels, and order.
- Keep the same list items, nesting, tables, blockquotes, and examples in order.
- Keep one target paragraph per source paragraph.

COPY EXACTLY:
- fenced code blocks, including any comments inside them
- technical inline code, commands, paths, config keys, API names, and error strings
- URLs (translate the link text)

FRONTMATTER:
- Translate title, description, summary, and keywords.
- Copy every other key unchanged, including translationKey, date, slug, aliases, and tags.
- Set source_lang: {{source_language}}, target_lang: {{target_language}}, draft: true, reviewed: false.

Write the complete translated file to target_path.
