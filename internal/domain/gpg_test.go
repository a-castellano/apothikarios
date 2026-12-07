//go:build integration_tests || unit_tests || domain_tests || domain_unit_tests

package domain

import (
	"context"
	"slices"
	"testing"
)

// The key of the test repository image: aptly lists the long ID of its
// primary key, while the fingerprint that aptly 1.6.3 lists is that of its
// signing subkey.
const (
	testRepositoryFingerprint = "EDD33E42C5BB182558923F493F4AEF2547056F49"
	testRepositoryKeyID       = "3F4AEF2547056F49"
	debianFingerprint         = "4CB50190207B4758A3F73A2C6ED0E7B82643E131"
	debianKeyID               = "6ED0E7B82643E131"
	nodesourceFingerprint     = "6F71F525282841EEDAF851B42F59B5F99B1BE0B4"
	nodesourceKeyID           = "2F59B5F99B1BE0B4"
)

// keyNames returns the names of verification keys, to compare them.
//
// This function was written by an AI agent (Claude).
func keyNames(keys []VerificationKey) []string {
	var result []string
	for _, key := range keys {
		result = append(result, key.Name)
	}
	return result
}

// keyIDs returns the key IDs of keys in aptly, to compare them.
//
// This function was written by an AI agent (Claude).
func keyIDs(keys []AptlyVerificationKey) []string {
	var result []string
	for _, key := range keys {
		result = append(result, key.KeyID)
	}
	return result
}

// TestSigningKeyOf checks that a publication is signed with the signing key
// it names (REQ-063), with every field of the key, and that an unsigned
// publication, or one that names a key the configuration does not have, has
// no signing key.
//
// This test was written by an AI agent (Claude).
func TestSigningKeyOf(t *testing.T) {
	gpg := validConfiguration().GPG

	key := gpg.SigningKeyOf(Publication{Signing: PublicationSigning{Key: "release"}})
	want := SigningKey{
		Name: "release", KeyID: "0123456789ABCDEF0123456789ABCDEF01234567",
		PassphraseFile: "/etc/aptly/release.pass", Keyring: "release.gpg", SecretKeyring: "release-secret.gpg",
	}
	if key == nil || *key != want {
		t.Fatalf("got %+v, want %+v", key, want)
	}
	if key := gpg.SigningKeyOf(Publication{Signing: PublicationSigning{Unsigned: true}}); key != nil {
		t.Errorf("unsigned publication: got %+v, want nil", key)
	}
	if key := gpg.SigningKeyOf(Publication{Signing: PublicationSigning{Key: "archive"}}); key != nil {
		t.Errorf("unknown signing key: got %+v, want nil", key)
	}
}

// TestLongKeyID checks that a fingerprint is reduced to its last 16
// characters in upper case, as aptly lists key IDs, and that a shorter ID is
// only turned into upper case.
//
// This test was written by an AI agent (Claude).
func TestLongKeyID(t *testing.T) {
	cases := map[string]string{
		testRepositoryFingerprint:                  testRepositoryKeyID,
		"edd33e42c5bb182558923f493f4aef2547056f49": testRepositoryKeyID,
		testRepositoryKeyID:                        testRepositoryKeyID,
		"3f4aef25":                                 "3F4AEF25",
	}
	for id, want := range cases {
		if got := longKeyID(id); got != want {
			t.Errorf("%s: got %s, want %s", id, got, want)
		}
	}
}

// TestCompareVerificationKeys checks which verification keys have to be
// added to aptly (REQ-023), which keys in aptly are missing from the
// configuration (REQ-024), and that the latter are not reported when the
// configuration says so (REQ-025). Keys are compared by the last 16
// characters of their fingerprints with the long key ID that aptly lists,
// whatever their case.
//
// This test was written by an AI agent (Claude).
func TestCompareVerificationKeys(t *testing.T) {
	testRepository := VerificationKey{Name: "test-repository", KeyIDs: []string{testRepositoryFingerprint}, ArmoredKey: "-----BEGIN PGP PUBLIC KEY BLOCK-----"}
	debian := VerificationKey{Name: "debian", KeyIDs: []string{debianFingerprint, nodesourceFingerprint}, Keyserver: "hkp://keyserver.ubuntu.com:80"}
	lowercase := VerificationKey{Name: "lowercase", KeyIDs: []string{"edd33e42c5bb182558923f493f4aef2547056f49"}, Keyserver: "hkp://keyserver.ubuntu.com:80"}
	inAptly := func(ids ...string) []AptlyVerificationKey {
		var keys []AptlyVerificationKey
		for _, id := range ids {
			keys = append(keys, AptlyVerificationKey{KeyID: id, UserIDs: []string{"user " + id}})
		}
		return keys
	}

	cases := []struct {
		name          string
		keys          VerificationKeys
		actual        []AptlyVerificationKey
		wantToAdd     []string
		wantUnmanaged []string
	}{
		{"no keys anywhere", VerificationKeys{ReportUnmanaged: true}, nil, nil, nil},
		{
			"every key already in aptly",
			VerificationKeys{ReportUnmanaged: true, Keys: []VerificationKey{testRepository, debian}},
			inAptly(nodesourceKeyID, testRepositoryKeyID, debianKeyID),
			nil, nil,
		},
		{
			"keys missing from aptly, in the order of the configuration",
			VerificationKeys{ReportUnmanaged: true, Keys: []VerificationKey{debian, testRepository}},
			nil,
			[]string{"debian", "test-repository"}, nil,
		},
		{
			"key with one of its key IDs missing",
			VerificationKeys{ReportUnmanaged: true, Keys: []VerificationKey{testRepository, debian}},
			inAptly(testRepositoryKeyID, debianKeyID),
			[]string{"debian"}, nil,
		},
		{
			"lowercase key IDs, of the configuration and of aptly",
			VerificationKeys{ReportUnmanaged: true, Keys: []VerificationKey{lowercase}},
			inAptly("3f4aef2547056f49"),
			nil, nil,
		},
		{
			"keys in aptly missing from the configuration, in the order of aptly",
			VerificationKeys{ReportUnmanaged: true, Keys: []VerificationKey{testRepository}},
			inAptly(nodesourceKeyID, testRepositoryKeyID, debianKeyID),
			nil, []string{nodesourceKeyID, debianKeyID},
		},
		{
			"unmanaged keys not reported",
			VerificationKeys{ReportUnmanaged: false, Keys: []VerificationKey{debian}},
			inAptly(testRepositoryKeyID, debianKeyID),
			[]string{"debian"}, nil,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := CompareVerificationKeys(context.Background(), c.keys, c.actual)
			if names := keyNames(got.ToAdd); !slices.Equal(names, c.wantToAdd) {
				t.Errorf("to add: got %v, want %v", names, c.wantToAdd)
			}
			if ids := keyIDs(got.Unmanaged); !slices.Equal(ids, c.wantUnmanaged) {
				t.Errorf("unmanaged: got %v, want %v", ids, c.wantUnmanaged)
			}
		})
	}
}

// TestCompareVerificationKeysKeepsKeys checks that the keys to add are
// returned whole, so that they can be added from their keyserver or their
// armored key, and that unmanaged keys keep their user IDs, to show them.
//
// This test was written by an AI agent (Claude).
func TestCompareVerificationKeysKeepsKeys(t *testing.T) {
	key := VerificationKey{Name: "test-repository", KeyIDs: []string{testRepositoryFingerprint}, ArmoredKey: "-----BEGIN PGP PUBLIC KEY BLOCK-----"}
	unmanaged := AptlyVerificationKey{KeyID: debianKeyID, UserIDs: []string{"Debian Archive Automatic Signing Key"}}
	got := CompareVerificationKeys(context.Background(), VerificationKeys{ReportUnmanaged: true, Keys: []VerificationKey{key}}, []AptlyVerificationKey{unmanaged})

	if len(got.ToAdd) != 1 || got.ToAdd[0].ArmoredKey != key.ArmoredKey || !slices.Equal(got.ToAdd[0].KeyIDs, key.KeyIDs) {
		t.Errorf("to add: got %+v, want %+v", got.ToAdd, key)
	}
	if len(got.Unmanaged) != 1 || !slices.Equal(got.Unmanaged[0].UserIDs, unmanaged.UserIDs) {
		t.Errorf("unmanaged: got %+v, want %+v", got.Unmanaged, unmanaged)
	}
}

// TestCompareVerificationKeysSpan checks the span of CompareVerificationKeys
// and its counts.
//
// This test was written by an AI agent (Claude).
func TestCompareVerificationKeysSpan(t *testing.T) {
	recorder := recordSpans(t)
	keys := VerificationKeys{ReportUnmanaged: true, Keys: []VerificationKey{
		{Name: "test-repository", KeyIDs: []string{testRepositoryFingerprint}},
		{Name: "debian", KeyIDs: []string{debianFingerprint}},
	}}
	CompareVerificationKeys(context.Background(), keys, []AptlyVerificationKey{{KeyID: testRepositoryKeyID}, {KeyID: nodesourceKeyID}})

	spans := recorder.Ended()
	if len(spans) != 1 || spans[0].Name() != "CompareVerificationKeys" {
		t.Fatalf("got spans %v, want one CompareVerificationKeys span", spans)
	}
	counts := map[string]int64{}
	for _, attribute := range spans[0].Attributes() {
		counts[string(attribute.Key)] = attribute.Value.AsInt64()
	}
	if counts[attributeVerificationKeysCount] != 2 || counts[attributeVerificationKeysToAdd] != 1 || counts[attributeVerificationKeysUnmanaged] != 1 {
		t.Fatalf("got counts %v, want 2 keys, 1 to add and 1 unmanaged", counts)
	}
}

// TestVerificationKeysBlockNothing checks that verification keys are not
// among the resources whose failures block others: no resource depends on a
// key, and mirrors, which verify their signatures with them, depend on
// nothing, so a key that fails to be added blocks no other resource.
//
// This test was written by an AI agent (Claude).
func TestVerificationKeysBlockNothing(t *testing.T) {
	configuration := validConfiguration()
	dependencies := NewDependencies(configuration.Resources)
	for _, ref := range dependencies.Order() {
		if !ref.Kind.Valid() {
			t.Errorf("%s is not a resource", ref)
		}
	}
	for _, mirror := range configuration.Resources.Mirrors {
		if got := dependencies.DependsOn(mirror.Ref()); got != nil {
			t.Errorf("%s depends on %v", mirror.Ref(), got)
		}
	}
}
