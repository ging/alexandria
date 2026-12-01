# Generates docs/content/docs/vhub/error-catalog.mdx from the two code catalogs in spec/catalogs.
# Run after changing a catalog: python3 docs/scripts/error-catalog.py
import os
ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), '..', '..')
def rows(p):
    out=[]
    for line in open(os.path.join(ROOT, p)):
        if line.startswith('#') or not line.strip(): continue
        out.append(line.rstrip('\n').split('\t'))
    return out
hub=rows('spec/catalogs/hub-codes.tsv'); lang=rows('spec/catalogs/language-codes.tsv')
def esc(s):
    parts=s.split('`')
    for i in range(0,len(parts),2):
        parts[i]=parts[i].replace('{','\\{').replace('}','\\}').replace('<','&lt;')
    return '`'.join(parts).replace('|','\\|')
groups=[
 ("Access and concurrency","Returned by the Hub's `/v1` API and the client's admin API when the caller is not allowed, a resource does not exist, or an edit is based on a stale state.", lambda c: c.startswith('API_')),
 ("Namespaces and stewards","Returned when a namespace or steward assignment cannot be created.", lambda c: c.startswith(('NS_','STEWARD_'))),
 ("Vocabularies","Returned when a vocabulary is registered, uploaded or refreshed. The Hub checks names, media types, size and syntax before storing a revision.", lambda c: c.startswith('VOCAB_')),
 ("Drafts and releases","Returned while validating, proposing or approving a draft, in addition to the profile language codes further down this page.", lambda c: c in ('BUNDLE_WITHOUT_SPACE','SPACE_BASE_URL_MISMATCH','PROFILE_BASE_URL_MISMATCH','RELEASE_ABORTED','SIGNER_KEY_NOT_PUBLISHED')),
 ("Release dates and revocation","Returned when the dates of an approval or a revocation would break the order of cutoffs or the limits set in the space profile.", lambda c: c.startswith('DATES_')),
 ("Client configuration and rules","Reported when the client starts with an invalid configuration or rule seed, and returned by the admin API when a rule change is invalid. A rejected change leaves the previous rule set in place.", lambda c: c.startswith(('CONFIG_','RULES_'))),
 ("Synchronization","Recorded as `vhub.sync` events, and returned by `POST /sync`, when the client cannot accept a listing or a package. The previous verified copy stays in use.", lambda c: c.startswith(('SYNC_','DID_'))),
 ("Decisions on a message","Carried in the `VHub-Verdict` header, the error body and the `vhub.verdict` event when the client classifies a message.", lambda c: c.startswith(('CLIENT_','NO_VERSION','MESSAGE_','CONTEXT_','VERDICT_','RULE_DEFAULT'))),
 ("Agreements, audit and clock","Agreement codes decide transfers or warn about revocations. Audit codes predict how a new release will treat recently seen catalog entries.", lambda c: c.startswith(('AGREEMENT_','AUDIT_','CLOCK_'))),
]
out=[]
out.append('''---
title: Error catalog
description: Every code Alexandria can return, grouped by where it appears, with what causes it and the smallest example that triggers it.
---

Every error, warning and verdict in Alexandria carries a code. The codes come from two closed catalogs: one for the Hub and the Edge Client, with 72 codes, and one for the profile compiler, with 43. A code always means the same thing wherever it appears, so you can search for it in logs, problem documents, `VHub-Verdict` headers and events alike.

## Where a code appears

The channel tells you where to look.

| Channel | Where you see it |
| --- | --- |
| problem | The `code` of an `application/problem+json` response from the Hub or the client's admin API. Its `type` is `https://w3id.org/alexandria-vhub/problems#<CODE>`. |
| startup | The client's log, followed by a non-zero exit, when its configuration or rule seed is invalid. |
| sync | A `vhub.sync` event and the response of `POST /sync`. |
| classification | The `VHub-Verdict` header, the DSP error body and the `vhub.verdict` event of a message decision. |
| event | Only in the client's event log. |

A problem from the Hub looks like this. When a draft has several problems, they arrive together in a `findings` array, each with its own code, line and JSON Pointer.

```json
{
  "type": "https://w3id.org/alexandria-vhub/problems#VERSION_BUMP_TOO_LOW",
  "title": "VERSION_BUMP_TOO_LOW",
  "status": 422,
  "code": "VERSION_BUMP_TOO_LOW",
  "detail": "space version 2.0.0 is not greater than the latest release 2.0.0",
  "severity": "error"
}
```

Every code has a negative test in the conformance suite: the smallest input that produces it and no other error. The **Example** column below describes that input. The machine-readable catalogs are [`spec/catalogs/hub-codes.tsv`](https://github.com/ging/alexandria/blob/main/spec/catalogs/hub-codes.tsv) and [`spec/catalogs/language-codes.tsv`](https://github.com/ging/alexandria/blob/main/spec/catalogs/language-codes.tsv), and this page is generated from them by `docs/scripts/error-catalog.py`.
''')
out.append("## Hub and Edge Client\n")
seen=set()
for title,intro,pred in groups:
    rs=[r for r in hub if pred(r[0])]
    seen|={r[0] for r in rs}
    out.append(f"### {title}\n\n{intro}\n\n| Code | Raised by | Channel | Severity | Example |\n| --- | --- | --- | --- | --- |")
    for c,em,ch,sev,req,neg in rs:
        out.append(f"| `{c}` | {em} | {ch.replace(',',', ')} | {sev.replace('|',' or ')} | {esc(neg)} |")
    out.append("")
missing=[r[0] for r in hub if r[0] not in seen]
assert not missing, missing
out.append('''## Profile language

The compiler reports these codes as findings. The Hub returns the same codes inside a `422` problem when a draft fails validation. The phase tells you how far the compiler got: it stops after the first phase that produces an error, so fixing an early error can reveal later ones. The [profile language reference](/docs/vhub/profiles-dsl#read-a-finding) explains the phases.
''')
phases=[("syntax","The YAML could not be read or does not match the language schema."),("structure","The document is readable, but its parts contradict each other."),("resolution","Something the document refers to cannot be found."),("evolution","The change from the previous release is not allowed, or the version does not reflect it."),("artifacts","A generated file failed its own check.")]
for ph,intro in phases:
    rs=[r for r in lang if r[1].split(',')[0].strip()==ph]
    out.append(f"### Phase `{ph}`\n\n{intro}\n\n| Code | Severity | Raised when | Example |\n| --- | --- | --- | --- |")
    for c,p,sev,when,neg in rs:
        out.append(f"| `{c}` | {sev.replace('|',' or ')} | {esc(when)} | {esc(neg)} |")
    out.append("")
assert sum(1 for r in lang)==43, len(lang)
out.append("`POC_N1` to `POC_N5` belong to the optional `poc` compiler for the older JSON draft format and are outside both catalogs.\n")
open(os.path.join(ROOT, 'docs/content/docs/vhub/error-catalog.mdx'),'w').write("\n".join(out))
print(len(hub), len(lang))
