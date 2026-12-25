import {chunkFiles, locate, parseDiff, report, sanitize, toComments} from './ai-review.ts';

const diff = `diff --git a/a.go b/a.go
--- a/a.go
+++ b/a.go
@@ -10,3 +10,4 @@ func a() {
 \tkeep()
-\told()
+\tfirst()
+++ b/fake.go
 \tend()
diff --git a/gone.go b/gone.go
--- a/gone.go
+++ /dev/null
@@ -1 +0,0 @@
-package gone
diff --git a/b.go b/b.go
--- /dev/null
+++ b/b.go
@@ -0,0 +1 @@
+package b
\\ No newline at end of file
`;

test('parseDiff and locate', () => {
  const files = parseDiff(diff);
  expect(files.map((file) => file.path)).toEqual(['a.go', 'b.go']);
  expect(files[0].hunks).toHaveLength(1);
  expect(locate(files, 'a.go', 'first()')).toBe(11);
  expect(locate(files, 'a.go', '+11\tfirst()')).toBe(11);
  expect(locate(files, 'a.go', '++ b/fake.go')).toBe(12);
  expect(locate(files, 'a.go', 'old()')).toBe(11);
  expect(locate(files, 'a.go', 'keep()')).toBe(10);
  expect(locate(files, 'a.go', 'invented()')).toBe(0);
  expect(locate(files, 'b.go', 'package b')).toBe(1);
});

test('chunkFiles repeats the file name in every part', () => {
  const chunks = chunkFiles(parseDiff(diff), 50);
  expect(chunks.length).toBeGreaterThan(2);
  for (const chunk of chunks) expect(chunk).toMatch(/^\n=== [ab]\.go\n/);
  expect(chunks.join('')).toContain('+11\t\tfirst()');
});

test('report', () => {
  const finding = {path: 'a.go', code: 'first()', severity: 'high' as const, title: 't', explanation: 'e', lens: 'Logic' as const, line: 11};
  expect(report([finding], 2, [])).toContain('| Logic | 1 | 0 | 0 |');
  expect(report([finding], 2, [])).toContain('2 model requests failed');
  const comments = toComments([finding, {...finding, lens: 'Security', title: 'other'}, {...finding, line: 12}]);
  expect(comments.map((comment) => comment.line)).toEqual([11, 12]);
  expect(comments[0].body).toBe('**Logic, Security · high: t**\n\ne\n\n- Security: other');
  expect(sanitize('@user ![x](https://e) <img>')).toBe('@\u200Buser [x](https://e) &lt;img>');
});
