# Generates the Postman collections from examples/mobility so the requests match the tutorials exactly.
# Run from anywhere: python3 postman/generate.py (needs PyYAML).
import os, sys, json, shutil, yaml
ROOT = sys.argv[1] if len(sys.argv) > 1 else os.path.join(os.path.dirname(os.path.abspath(__file__)), '..')
P = os.path.join(ROOT, 'postman', 'collections')
ex = lambda f: open(os.path.join(ROOT, 'examples', 'mobility', f)).read()
V1, V2 = ex('profile.yaml'), ex('profile-2.0.0.yaml')
REQ, AGR, TRF = ex('request.json'), ex('agreement.json'), ex('transfer.json')
req = json.loads(REQ)

class Lit(str): pass
def lit_rep(d, s): return d.represent_scalar('tag:yaml.org,2002:str', s, style='|')
yaml.SafeDumper.add_representer(Lit, lit_rep)

def dump(path, obj):
    os.makedirs(os.path.dirname(path), exist_ok=True)
    with open(path, 'w') as f:
        yaml.safe_dump(obj, f, sort_keys=False, allow_unicode=True, width=1000)

def status(code, extra=''):
    return f"pm.test('{code}', () => {{\n  pm.response.to.have.status({code});\n{extra}}});\n"
def code_is(code):
    return f"  pm.expect(pm.response.json().code).to.eql('{code}');\n"
def setvar(name, expr):
    return f"  pm.collectionVariables.set('{name}', {expr});\n"

def request(folder, name, order, method, url, body=None, ctype=None, script=None, headers=None, auth=None, description=None):
    r = {'$kind': 'http-request'}
    if description: r['description'] = description
    r['method'] = method; r['url'] = url; r['order'] = order
    hs = list(headers or [])
    if ctype: hs.insert(0, {'key': 'Content-Type', 'value': ctype})
    if hs: r['headers'] = hs
    if body is not None: r['body'] = {'type': 'text', 'content': Lit(body) if '\n' in body else body}
    if auth is not None: r['auth'] = auth
    if script: r['scripts'] = [{'type': 'afterResponse', 'language': 'text/javascript', 'code': Lit(script)}]
    dump(os.path.join(folder, name + '.request.yaml'), r)

def folder(coll, name, order, description, auth=None):
    d = os.path.join(P, coll, name)
    f = {'$kind': 'request-group', 'description': description, 'order': order}
    if auth: f['auth'] = auth
    dump(os.path.join(d, '.resources', 'definition.yaml'), f)
    return d

bearer = lambda v: {'type': 'bearer', 'credentials': {'token': '{{' + v + '}}'}}
noauth = {'type': 'noauth'}
for c in ('Alexandria-Server', 'Alexandria-Client'):
    shutil.rmtree(os.path.join(P, c), ignore_errors=True)

LAB = """Run the lab from the quickstart (https://ging.github.io/alexandria/docs/getting-started/quickstart/) with the shared clock file var/clock set to 2026-09-01T09:00:00Z.
Mint long-lived lab tokens and paste them into the alexandria-local environment:
  ./bin/fake-idp token -clock-file var/clock --ttl 2400h --sub ana --admin   -> adminToken
  ./bin/fake-idp token -clock-file var/clock --ttl 2400h --sub sergio        -> stewardToken
  ./bin/fake-idp token -clock-file var/clock --ttl 2400h --sub eve           -> unprivilegedToken
Turn off SSL certificate verification in Postman for the self-signed lab certificate.
Folders are meant to run in order on a fresh lab. Some folders ask you to move var/clock first; their description says when."""

# ---------------- Server collection
S = 'Alexandria-Server'
dump(os.path.join(P, S, '.resources', 'definition.yaml'), {
  '$kind': 'collection',
  'description': Lit("alexandria-server API for Vocabulary Hub 0.4: the /v1 management API and the public /pub tree, following the GreenCity Mobility tutorials.\n\n" + LAB + "\n"),
  'variables': {k: '' for k in ['stewardId', 'tempStewardId', 'draftId', 'draftEtag', 'candidateId', 'draft2Id', 'candidate2Id', 'manifestSegment', 'blobHex']},
  'auth': bearer('stewardToken'),
  'scripts': [{'type': 'http:afterResponse', 'language': 'text/javascript', 'code': Lit(
"""if (pm.response.code >= 400 && pm.request.url.toString().includes('/v1/')) {
  pm.test('problem+json typed by its catalog code', () => {
    pm.expect(pm.response.headers.get('Content-Type')).to.include('application/problem+json');
    const p = pm.response.json();
    if (p.code) {
      pm.expect(p.type).to.eql('https://w3id.org/alexandria-vhub/problems#' + p.code);
    }
  });
}
""")}],
})
H = '{{hubUrl}}'; NS = H + '/v1/namespaces/{{namespace}}'

d = folder(S, '00 Lab identity provider', 1000, 'The lab identity provider that signs the tokens in the environment. Not for production.', noauth)
request(d, 'OIDC discovery', 1000, 'GET', '{{idpUrl}}/.well-known/openid-configuration', script=status(200, "  pm.expect(pm.response.json().issuer).to.eql(pm.environment.get('idpUrl'));\n"))
request(d, 'JWKS', 2000, 'GET', '{{idpUrl}}/jwks.json', script=status(200, "  pm.expect(pm.response.json().keys).to.be.an('array');\n"))

d = folder(S, '01 Namespaces and stewards', 2000, 'Ana, the administrator, creates the mobility namespace and appoints Sergio as its steward.', bearer('adminToken'))
request(d, 'Create namespace mobility', 1000, 'POST', H + '/v1/namespaces', '{"slug":"{{namespace}}","title":"GreenCity Mobility"}', 'application/json',
        status(201, "  pm.expect(pm.response.json().slug).to.eql(pm.environment.get('namespace'));\n"))
request(d, 'List namespaces', 2000, 'GET', H + '/v1/namespaces', auth=noauth, script=status(200, "  pm.expect(pm.response.json()['@graph']).to.be.an('array');\n"))
request(d, 'Get namespace', 3000, 'GET', NS, auth=noauth, script=status(200))
request(d, 'Appoint steward sergio', 4000, 'POST', NS + '/stewards', '{"iss":"{{idpUrl}}","sub":"sergio"}', 'application/json',
        status(201, setvar('stewardId', "pm.response.json().id.split('/').pop()")))
request(d, 'Appoint temporary steward', 5000, 'POST', NS + '/stewards', '{"iss":"{{idpUrl}}","sub":"temp","label":"Temporary steward"}', 'application/json',
        status(201, setvar('tempStewardId', "pm.response.json().id.split('/').pop()")))
request(d, 'List stewards', 6000, 'GET', NS + '/stewards', script=status(200, "  pm.expect(pm.response.json()['@graph'].length).to.eql(2);\n"))
request(d, 'Remove temporary steward', 7000, 'DELETE', NS + '/stewards/{{tempStewardId}}', script=status(204))

d = folder(S, '02 Vocabularies', 3000, 'Sergio registers the compiled mobility vocabulary as a hosted vocabulary and mirrors the DCAT-AP context served by the lab connector as a proxy vocabulary.')
VOCAB_TTL = "@prefix mob: <https://mobility.example/ns/> .\n@prefix odrl: <http://www.w3.org/ns/odrl/2/> .\n@prefix rdfs: <http://www.w3.org/2000/01/rdf-schema#> .\n\nmob:shareTelemetry a odrl:Action ;\n    rdfs:label \"Share Telemetry\"@en .\n\nmob:region a odrl:LeftOperand ;\n    rdfs:label \"Authorized Region\"@en .\n"
request(d, 'Register hosted vocabulary', 1000, 'POST', NS + '/vocabularies', '{"name":"mobility-vocab","kind":"hosted","media_type":"text/turtle"}', 'application/json', status(201))
request(d, 'Upload hosted vocabulary content', 2000, 'PUT', NS + '/vocabularies/mobility-vocab/content', VOCAB_TTL, 'text/turtle',
        status(201, "  pm.expect(pm.response.json().n).to.eql(1);\n"))
request(d, 'Upload the same bytes again', 3000, 'PUT', NS + '/vocabularies/mobility-vocab/content', VOCAB_TTL, 'text/turtle',
        status(200, "  pm.expect(pm.response.json().n).to.eql(1);\n"), description='Identical bytes keep the existing revision.')
request(d, 'Register proxy vocabulary', 4000, 'POST', NS + '/vocabularies', '{"name":"dcat-ap-context","kind":"proxy","media_type":"application/ld+json","upstream":"{{connectorUrl}}/dcat-ap.jsonld"}', 'application/json', status(201))
request(d, 'Refresh proxy vocabulary', 5000, 'POST', NS + '/vocabularies/dcat-ap-context:refresh', script=
        "pm.test('200 or 201', () => {\n  pm.expect([200, 201]).to.include(pm.response.code);\n});\n")
request(d, 'List vocabularies', 6000, 'GET', NS + '/vocabularies', auth=noauth, script=status(200))
request(d, 'Get vocabulary', 7000, 'GET', NS + '/vocabularies/mobility-vocab', auth=noauth, script=status(200))
request(d, 'Latest revision redirect', 8000, 'GET', H + '/pub/{{namespace}}/vocab/mobility-vocab', auth=noauth,
        description='Turn off automatic redirects in Postman to see the 303.', script=
        "pm.test('303 or followed', () => {\n  pm.expect([200, 303]).to.include(pm.response.code);\n});\n")
request(d, 'Revision 1 bytes', 9000, 'GET', H + '/pub/{{namespace}}/vocab/mobility-vocab/r/1', auth=noauth,
        script=status(200, "  pm.expect(pm.response.text()).to.include('mob:shareTelemetry');\n"))

d = folder(S, '03 Release 1.0.0', 4000, 'Sergio submits examples/mobility/profile.yaml as a draft, validates it, proposes it and approves the candidate.')
request(d, 'Create draft', 1000, 'POST', NS + '/drafts', V1, 'application/yaml',
        status(201, setvar('draftId', "pm.response.json().id.split('/').pop()") + setvar('draftEtag', "pm.response.headers.get('ETag')")))
request(d, 'Get draft', 2000, 'GET', NS + '/drafts/{{draftId}}', script=status(200, setvar('draftEtag', "pm.response.headers.get('ETag')")))
request(d, 'Replace draft with If-Match', 3000, 'PUT', NS + '/drafts/{{draftId}}', V1, 'application/yaml',
        status(200, setvar('draftEtag', "pm.response.headers.get('ETag')")), headers=[{'key': 'If-Match', 'value': '{{draftEtag}}'}])
request(d, 'Validate draft', 4000, 'POST', NS + '/drafts/{{draftId}}:validate', script=status(200,
        "  const r = pm.response.json();\n  pm.expect(r.valid).to.eql(true);\n  pm.expect(r.class).to.eql('initial');\n"))
request(d, 'Propose candidate', 5000, 'POST', NS + '/drafts/{{draftId}}:propose', script=status(201, setvar('candidateId', "pm.response.json().id.split('/').pop()")))
request(d, 'Get candidate', 6000, 'GET', NS + '/candidates/{{candidateId}}', script=status(200, "  pm.expect(pm.response.json().version).to.eql('1.0.0');\n"))
request(d, 'Get a compiled file of the candidate', 7000, 'GET', NS + '/candidates/{{candidateId}}/files/profiles/odrl/mobility/1.0.0/schema.json', script=status(200))
request(d, 'Approve candidate', 8000, 'POST', NS + '/candidates/{{candidateId}}:approve', '{}', 'application/json', status(201,
        "  const s = pm.response.json().credentialSubject;\n  pm.expect(s.version).to.eql('1.0.0');\n  pm.expect(s.enforced_from).to.eql(s.published_at);\n"))

d = folder(S, '04 Published files', 5000, 'Everything a participant can read without a token: the signed listing and records, the files of the release and the Hub context.', noauth)
request(d, 'Signed version listing', 1000, 'GET', NS + '/versions', script=status(200,
        "  const l = pm.response.json();\n  pm.expect(l.credentialSubject.versions.length).to.be.above(0);\n" +
        setvar('manifestSegment', "l.credentialSubject.versions[0].manifest.replace('ni:///sha-256;', '')")))
request(d, 'Version record 1.0.0', 2000, 'GET', NS + '/versions/1.0.0', script=status(200))
request(d, 'Namespace root redirect', 3000, 'GET', H + '/pub/{{namespace}}', description='Redirects to the current ODRL context.', script=
        "pm.test('303 or followed', () => {\n  pm.expect([200, 303]).to.include(pm.response.code);\n});\n")
request(d, 'Current JSON Schema of the profile', 4000, 'GET', H + '/pub/{{namespace}}/profiles/odrl/mobility/schema.json', description='Follows to the newest version in force that contains the profile.', script=
        "pm.test('303 or followed', () => {\n  pm.expect([200, 303]).to.include(pm.response.code);\n});\n")
request(d, 'Versioned file', 5000, 'GET', H + '/pub/{{namespace}}/1.0.0/profiles/odrl/mobility/1.0.0/shapes.ttl', script=status(200,
        "  pm.expect(pm.response.headers.get('Cache-Control')).to.include('immutable');\n"))
request(d, 'Package manifest by digest', 6000, 'GET', H + '/pub/packages/{{manifestSegment}}/manifest.json', script=status(200,
        "  const files = pm.response.json().credentialSubject.files;\n  pm.expect(files).to.be.an('array');\n" +
        "  // Digests are ni:///sha-256;<base64url>. The blob route takes the same digest in hex.\n" + setvar('blobHex', "Array.from(atob(files[0].digest.split(';')[1].replace(/-/g, '+').replace(/_/g, '/').padEnd(44, '=')), c => c.charCodeAt(0).toString(16).padStart(2, '0')).join('')")))
request(d, 'File by SHA-256', 7000, 'GET', H + '/pub/blobs/sha256/{{blobHex}}', script=status(200))
request(d, 'Hub JSON-LD context', 8000, 'GET', H + '/pub/_vhub/v1/context.jsonld', script=status(200))
request(d, 'Hub vocabulary', 9000, 'GET', H + '/pub/_vhub/v1/vocab.ttl', script=status(200))

d = folder(S, '05 Release 2.0.0 (breaking)', 6000, 'Before running this folder, move the lab clock:  echo 2026-10-01T10:00:00Z > var/clock\nSergio submits examples/mobility/profile-2.0.0.yaml, which retires mob:shareTelemetry.')
request(d, 'Create draft 2.0.0', 1000, 'POST', NS + '/drafts', V2, 'application/yaml', status(201, setvar('draft2Id', "pm.response.json().id.split('/').pop()")))
request(d, 'Validate draft 2.0.0', 2000, 'POST', NS + '/drafts/{{draft2Id}}:validate', script=status(200, "  pm.expect(pm.response.json().class).to.eql('breaking');\n"))
request(d, 'Propose candidate 2.0.0', 3000, 'POST', NS + '/drafts/{{draft2Id}}:propose', script=status(201, setvar('candidate2Id', "pm.response.json().id.split('/').pop()")))
request(d, 'Approve with a grace window below the minimum (422)', 4000, 'POST', NS + '/candidates/{{candidate2Id}}:approve', '{"grace_window":"P3D"}', 'application/json', status(422, code_is('DATES_GRACE_TOO_SHORT')))
request(d, 'Approve candidate 2.0.0', 5000, 'POST', NS + '/candidates/{{candidate2Id}}:approve', '{}', 'application/json', status(201,
        "  const s = pm.response.json().credentialSubject;\n  pm.expect(s.new_content_from).to.eql('2026-10-03T10:00:00Z');\n  pm.expect(s.enforced_from).to.eql('2026-11-02T10:00:00Z');\n"))
request(d, 'Version record 2.0.0', 6000, 'GET', NS + '/versions/2.0.0', auth=noauth, script=status(200))

d = folder(S, '06 Events', 7000, 'The append-only event log of the Hub.')
request(d, 'Namespace events (steward)', 1000, 'GET', NS + '/events?limit=20', script=status(200, "  pm.expect(pm.response.json()['@graph'].length).to.be.above(0);\n"))
request(d, 'All events (administrator)', 2000, 'GET', H + '/v1/events?limit=20', auth=bearer('adminToken'), script=status(200))

d = folder(S, '07 Errors', 8000, 'Requests that fail on purpose. Each response is a problem document with a catalog code.')
request(d, 'Missing token (401)', 1000, 'POST', H + '/v1/namespaces', '{"slug":"parking"}', 'application/json', status(401, code_is('API_UNAUTHENTICATED')), auth=noauth)
request(d, 'Principal without a role (403)', 2000, 'POST', NS + '/drafts', V1, 'application/yaml', status(403, code_is('API_FORBIDDEN_ROLE')), auth=bearer('unprivilegedToken'))
request(d, 'Administrator reading namespace events (403)', 3000, 'GET', NS + '/events', script=status(403, code_is('API_FORBIDDEN_ROLE')), auth=bearer('adminToken'))
request(d, 'Invalid namespace slug (422)', 4000, 'POST', H + '/v1/namespaces', '{"slug":"Mobility!"}', 'application/json', status(422, code_is('NS_SLUG_INVALID')), auth=bearer('adminToken'))
request(d, 'Namespace already exists (409)', 5000, 'POST', H + '/v1/namespaces', '{"slug":"{{namespace}}"}', 'application/json', status(409, code_is('NS_EXISTS')), auth=bearer('adminToken'))
request(d, 'Replace draft without If-Match (428)', 6000, 'PUT', NS + '/drafts/{{draftId}}', V1, 'application/yaml', status(428, code_is('API_PRECONDITION_REQUIRED')))
request(d, 'Replace draft with a stale ETag (412)', 7000, 'PUT', NS + '/drafts/{{draftId}}', V1, 'application/yaml', status(412, code_is('API_PRECONDITION_FAILED')), headers=[{'key': 'If-Match', 'value': '"stale"'}])
request(d, 'Approve an approved candidate (409)', 8000, 'POST', NS + '/candidates/{{candidateId}}:approve', '{}', 'application/json', status(409, code_is('API_INVALID_STATE')))
request(d, 'Propose a version that is already published (422)', 9000, 'POST', NS + '/drafts/{{draft2Id}}:propose', script=status(422, code_is('VERSION_BUMP_TOO_LOW')),
        description='The draft for 2.0.0 is still open, but 2.0.0 is already released.')

d = folder(S, '08 Revocation', 9000, 'Before running this folder, move the lab clock:  echo 2026-11-10T00:00:00Z > var/clock\nRevocation affects existing agreements. Run it last.')
request(d, 'Revoke without justification (422)', 1000, 'POST', NS + '/versions/1.0.0:revoke', '{}', 'application/json', status(422, code_is('DATES_JUSTIFICATION_REQUIRED')))
request(d, 'Revoke version 1.0.0', 2000, 'POST', NS + '/versions/1.0.0:revoke', '{"justification":"mob:shareTelemetry exposed precise vehicle positions"}', 'application/json',
        status(200, "  pm.expect(pm.response.json().credentialSubject.revoked_from).to.eql('2026-11-12T00:00:00Z');\n"))
request(d, 'Revoke the only version in force (422)', 3000, 'POST', NS + '/versions/2.0.0:revoke', '{"justification":"test"}', 'application/json', status(422, code_is('DATES_REVOKE_LEAVES_NO_HEAD')))

# ---------------- Client collection
C = 'Alexandria-Client'
A = '{{clientAdmin}}'; I = '{{clientIngress}}'
dump(os.path.join(P, C, '.resources', 'definition.yaml'), {
  '$kind': 'collection',
  'description': Lit("alexandria-client admin API and DSP listeners for Vocabulary Hub 0.4, following the GreenCity Mobility tutorials.\n\nStart the client as in the third tutorial (https://ging.github.io/alexandria/docs/tutorials/03-edge-validation-sidecar/) after the Server collection has published 1.0.0:\n  ./bin/alexandria-client -config config/client.yaml -clock-file var/clock -namespace mobility -hub-did <issuer of the listing> -state-dir var/mobility-client\nThe admin listener has no authentication. Folders 03 and 04 ask you to move var/clock first.\n"),
  'variables': {'rulesEtag': '', 'providerPid': req['providerPid'], 'consumerPid': req['consumerPid'], 'agreementId': json.loads(AGR)['agreement']['@id']},
  'auth': noauth,
})
d = folder(C, '01 Status and synchronization', 1000, 'What the client holds and how healthy it is.')
request(d, 'Synchronize now', 1000, 'POST', A + '/sync', script=status(200, "  pm.expect(['Active', 'Transition']).to.include(pm.response.json().state);\n"))
request(d, 'Status', 2000, 'GET', A + '/status', script=status(200, "  pm.expect(pm.response.json().state).to.be.a('string');\n"))
request(d, 'Versions held', 3000, 'GET', A + '/versions', script=status(200))
request(d, 'Liveness', 4000, 'GET', A + '/healthz', script=status(200))
request(d, 'Readiness', 5000, 'GET', A + '/readyz', script=status(200))
request(d, 'Metrics', 6000, 'GET', A + '/metrics', script=status(200, "  pm.expect(pm.response.text()).to.include('vhub_listing_age_seconds');\n"))
request(d, 'Latest audit report', 7000, 'GET', A + '/audit/reports/latest', script=
        "pm.test('200 or 404', () => {\n  pm.expect([200, 404]).to.include(pm.response.code);\n});\n")

def explain(action=None, path='/negotiations/{{providerPid}}/request', body=REQ):
    b = json.loads(body)
    if action: b['offer']['permission'][0]['action'] = action
    return json.dumps({'listener': 'dsp-ingress', 'method': 'POST', 'path': path, 'body': b}, indent=2)
d = folder(C, '02 Rules and explain', 2000, 'Read the rule set, explain decisions without forwarding anything, and change rules under If-Match.')
request(d, 'Rule set', 1000, 'GET', A + '/rules', script=status(200, setvar('rulesEtag', "pm.response.headers.get('ETag')")))
request(d, 'Rule contract-request', 2000, 'GET', A + '/rules/contract-request', script=status(200, "  pm.expect(pm.response.json().mode).to.eql('enforce');\n"))
request(d, 'Explain the sample request', 3000, 'POST', A + '/rules:explain', explain(), 'application/json', status(200, "  pm.expect(pm.response.json().action).to.eql('forward');\n"))
request(d, 'Explain a prohibited action', 4000, 'POST', A + '/rules:explain', explain('delete'), 'application/json', status(200, "  pm.expect(pm.response.json().action).to.eql('reject');\n"))
ENF = lambda rid: (
    "pm.test('200', () => {\n  pm.response.to.have.status(200);\n" + setvar('rulesEtag', "pm.response.headers.get('ETag')") + "});\n")
def rule_body(rid):
    rules = json.load(open(os.path.join(ROOT, 'deploy', 'rules.seed.json')))['rules']
    r = next(x for x in rules if x['id'] == rid); r = dict(r); r['mode'] = 'enforce'
    return json.dumps(r, indent=2)
request(d, 'Enforce contract-agreement-in', 5000, 'PUT', A + '/rules/contract-agreement-in', rule_body('contract-agreement-in'), 'application/json', ENF('contract-agreement-in'), headers=[{'key': 'If-Match', 'value': '{{rulesEtag}}'}])
request(d, 'Enforce transfer-request', 6000, 'PUT', A + '/rules/transfer-request', rule_body('transfer-request'), 'application/json', ENF('transfer-request'), headers=[{'key': 'If-Match', 'value': '{{rulesEtag}}'}])
request(d, 'Add a rule with an existing id (422)', 7000, 'POST', A + '/rules', rule_body('contract-request'), 'application/json', status(422, code_is('RULES_DUPLICATE_ID')), headers=[{'key': 'If-Match', 'value': '{{rulesEtag}}'}])
request(d, 'Change a rule without If-Match (428)', 8000, 'PUT', A + '/rules/contract-request', rule_body('contract-request'), 'application/json', status(428, code_is('API_PRECONDITION_REQUIRED')))
request(d, 'Change a rule with a stale revision (412)', 9000, 'PUT', A + '/rules/contract-request', rule_body('contract-request'), 'application/json', status(412, code_is('API_PRECONDITION_FAILED')), headers=[{'key': 'If-Match', 'value': '"1"'}])

d = folder(C, '03 DSP traffic', 3000, 'Messages sent to the dsp-ingress listener. The connector only receives what the client forwards.\nFor the warning and the agreement, move the clock into the grace window of 2.0.0 first:  echo 2026-10-10T12:00:00Z > var/clock  and run 01 / Synchronize now.')
bad_ctx = json.loads(REQ); bad_ctx['@context'].append('https://schema.org/')
request(d, 'Contract request with the old action', 1000, 'POST', I + '/negotiations/{{providerPid}}/request', REQ, 'application/json', status(200,
        "  const v = pm.response.headers.get('VHub-Verdict');\n  if (v) { pm.expect(v).to.include('VERDICT_NOT_IN_HEAD'); }\n"))
request(d, 'Contract request with a prohibited action (400)', 2000, 'POST', I + '/negotiations/{{providerPid}}/request', json.dumps({**req, 'offer': {**req['offer'], 'permission': [{'action': 'delete'}]}}, indent=2), 'application/json',
        status(400, code_is('VERDICT_VIOLATION') + "  pm.expect(pm.response.headers.get('VHub-Verdict')).to.include('violation');\n"))
request(d, 'Malformed JSON (400)', 3000, 'POST', I + '/negotiations/{{providerPid}}/request', '{"@type": "ContractRequestMessage",', 'application/json', status(400, code_is('MESSAGE_UNPARSEABLE')))
request(d, 'Context outside the release (400)', 4000, 'POST', I + '/negotiations/{{providerPid}}/request', json.dumps(bad_ctx, indent=2), 'application/json', status(400, code_is('CONTEXT_NOT_IN_PACKAGE')))
request(d, 'Agreement message', 5000, 'POST', I + '/negotiations/{{consumerPid}}/agreement', AGR, 'application/json', status(200))
request(d, 'Captured agreement', 6000, 'GET', A + '/agreements/{{agreementId}}', script=status(200, "  pm.expect(pm.response.json().version).to.eql('1.0.0');\n"))
request(d, 'Unknown agreement (404)', 7000, 'GET', A + '/agreements/urn:uuid:never-seen', script=status(404))
request(d, 'Transfer request under the agreement', 8000, 'POST', I + '/transfers/request', TRF, 'application/json', status(200))
request(d, 'Requests received by the lab connector', 9000, 'GET', '{{connectorUrl}}/_received', script=status(200))

d = folder(C, '04 After the revocation', 4000, 'Run after the Server collection revoked 1.0.0, with the clock past the revocation instant:  echo 2026-11-12T00:00:10Z > var/clock')
request(d, 'Synchronize now', 1000, 'POST', A + '/sync', script=status(200))
request(d, 'Transfer under the revoked agreement (400)', 2000, 'POST', I + '/transfers/request', TRF, 'application/json', status(400, code_is('AGREEMENT_VERSION_REVOKED')))
request(d, 'Agreement is no longer usable', 3000, 'GET', A + '/agreements/{{agreementId}}', script=status(200, "  pm.expect(pm.response.json().usable).to.eql(false);\n"))
print('ok')
