"""Ask before Claude edits the student's code or opens reference solutions.

File tools are checked by path. Shell commands are checked by pattern, which
catches ordinary use but can't catch everything.
"""
import json
import os
import re
import sys

STUDENT = ("engine", "game", "server")
STUDENT_FILES = ("go.mod", "go.sum")
BUILDER = "reference-builder"
EDITS = ("Edit", "Write", "NotebookEdit")

# A path component, not part of a longer word such as "game-loop" or "endgame/".
STUDENT_IN_SHELL = re.compile(r"(?<![\w.-])(?:engine|game|server)(?=/|[\s\"';|&)]|$)")
MODFILE_IN_SHELL = re.compile(r"(?<![\w/.-])(?:\./)?go\.(?:mod|sum)\b")
REFERENCE_IN_SHELL = re.compile(r"(?<![\w.-])reference(?=/|[\s\"';|&)]|$)")
WRITES = re.compile(
    r"(?<![0-9&])>{1,2}(?!&|\s*/dev/null)"
    r"|\b(?:rm|mv|cp|tee|touch|truncate|patch|install|rsync|ln)\b"
    r"|\b(?:sed|perl)\b[^|;&]*\s-\w*i"
    r"|\bgofmt\b[^|;&]*\s-w|\bgo\s+(?:fmt|fix|get|mod)\b"
    r"|\bgit\s+(?:checkout|restore|reset|clean|stash|apply)\b"
    r"|\bopen\(|write_text"
)
TREE_SEARCH = re.compile(r"\bgrep\b[^|;&]*\s-\w*[rR]|(?:^|[|;&]\s*)rg\b")


def decide(decision, reason):
    print(json.dumps({"hookSpecificOutput": {
        "hookEventName": "PreToolUse",
        "permissionDecision": decision,
        "permissionDecisionReason": reason,
    }}))
    sys.exit(0)


def main():
    event = json.load(sys.stdin)
    root = os.path.realpath(os.environ.get("CLAUDE_PROJECT_DIR") or event["cwd"])
    cwd = event.get("cwd") or root
    tool = event["tool_name"]
    args = event["tool_input"]
    builder = event.get("agent_type") == BUILDER

    def relative(path):
        full = os.path.realpath(os.path.join(cwd, os.path.expanduser(path)))
        return os.path.relpath(full, root)

    def student_edit():
        if builder:
            decide("deny", "reference-builder works only in reference/, never in the student's code.")
        decide("ask", "This changes the student's own code. Allow it only if you asked for this change.")

    def reference_access():
        if not builder:
            decide("ask", "This opens or changes reference solutions, which may contain spoilers.")

    if tool == "Bash":
        command = args.get("command", "")
        here = relative(".").split(os.sep)[0]
        if REFERENCE_IN_SHELL.search(command) or here == "reference":
            reference_access()
        touches = (STUDENT_IN_SHELL.search(command) or here in STUDENT
                   or (not builder and MODFILE_IN_SHELL.search(command)))
        if touches and WRITES.search(command):
            student_edit()
        if (not builder and here == "." and TREE_SEARCH.search(command)
                and os.path.isdir(os.path.join(root, "reference"))
                and re.search(r"\s\.(?:/)?(?:\s|$)", command)
                and "--exclude-dir" not in command):
            decide("deny", "This would search reference solutions. Search specific folders instead.")
        return

    path = args.get("file_path") or args.get("notebook_path") or args.get("path") or "."
    rel = relative(path)
    top = rel.split(os.sep)[0]
    if top == "reference":
        reference_access()
    if tool in EDITS and (top in STUDENT or rel in STUDENT_FILES):
        student_edit()
    if tool in ("Grep", "Glob") and rel == "." and not builder:
        if os.path.isdir(os.path.join(root, "reference")):
            decide("deny", "This would search reference solutions. Search specific folders instead.")


try:
    main()
except Exception as error:  # Unsure means ask, never silently allow.
    decide("ask", "The course guard could not check this call: %s" % error)
