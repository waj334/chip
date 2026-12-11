package aes

import (
	"bytes"
	stdaes "crypto/aes"
	"encoding/hex"
	"errors"
	"math/rand"
	"testing"

	"pkg.si-go.dev/chip/core/hal"
)

func unhex(t *testing.T, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func key16(t *testing.T, s string) (k [16]byte) {
	copy(k[:], unhex(t, s))
	return k
}

func TestSoftwareFIPS197(t *testing.T) {
	var pt [16]byte
	copy(pt[:], unhex(t, "00112233445566778899aabbccddeeff"))
	got, err := Software{}.EncryptBlock(key16(t, "000102030405060708090a0b0c0d0e0f"), pt)
	if err != nil || hex.EncodeToString(got[:]) != "69c4e0d86a7b0430d8cdb78070b4c55a" {
		t.Fatalf("FIPS-197 C.1: %x %v", got, err)
	}
	// FIPS-197 appendix B.
	copy(pt[:], unhex(t, "3243f6a8885a308d313198a2e0370734"))
	got, _ = Software{}.EncryptBlock(key16(t, "2b7e151628aed2a6abf7158809cf4f3c"), pt)
	if hex.EncodeToString(got[:]) != "3925841d02dc09fbdc118597196a0b32" {
		t.Fatalf("FIPS-197 B: %x", got)
	}
}

func TestSoftwareMatchesStdlib(t *testing.T) {
	rng := rand.New(rand.NewSource(197))
	for i := 0; i < 2000; i++ {
		var key, pt, want [16]byte
		rng.Read(key[:])
		rng.Read(pt[:])
		c, _ := stdaes.NewCipher(key[:])
		c.Encrypt(want[:], pt[:])
		if got, _ := (Software{}).EncryptBlock(key, pt); got != want {
			t.Fatalf("key %x pt %x: got %x want %x", key, pt, got, want)
		}
	}
}

type ccmVector struct {
	name, key, nonce, aad, plain string
	tag                          int
	out                          string
}

func TestCCMVectors(t *testing.T) {
	for _, v := range ccmVectors {
		key := key16(t, v.key)
		nonce, aad, plain, want := unhex(t, v.nonce), unhex(t, v.aad), unhex(t, v.plain), unhex(t, v.out)
		dst := make([]byte, len(plain)+v.tag)
		got, err := CCMSeal(Software{}, key, nonce, aad, plain, v.tag, dst)
		if err != nil || !bytes.Equal(got, want) {
			t.Fatalf("%s seal: %x %v, want %x", v.name, got, err, want)
		}
		pt, err := CCMOpen(Software{}, key, nonce, aad, want, v.tag, make([]byte, len(plain)))
		if err != nil || !bytes.Equal(pt, plain) {
			t.Fatalf("%s open: %x %v", v.name, pt, err)
		}
		// In place, both directions.
		buf := append(append([]byte(nil), plain...), make([]byte, v.tag)...)
		if got, err := CCMSeal(Software{}, key, nonce, aad, buf[:len(plain)], v.tag, buf); err != nil || !bytes.Equal(got, want) {
			t.Fatalf("%s in-place seal: %x %v", v.name, got, err)
		}
		if got, err := CCMOpen(Software{}, key, nonce, aad, buf, v.tag, buf); err != nil || !bytes.Equal(got, plain) {
			t.Fatalf("%s in-place open: %x %v", v.name, got, err)
		}
		if v.tag > 0 {
			bad := append([]byte(nil), want...)
			bad[len(bad)-1] ^= 1
			out := bytes.Repeat([]byte{0xAA}, len(plain))
			if _, err := CCMOpen(Software{}, key, nonce, aad, bad, v.tag, out); err != ErrAuthFailed {
				t.Fatalf("%s tampered: %v", v.name, err)
			}
			if !bytes.Equal(out, make([]byte, len(plain))) {
				t.Fatalf("%s tampered open left plaintext in dst: %x", v.name, out)
			}
		}
	}
}

func TestCCMParameters(t *testing.T) {
	var key [16]byte
	plain := make([]byte, 20)
	for _, tc := range []struct {
		name  string
		nonce int
		tag   int
		dst   int
	}{
		{"short nonce", 6, 4, 24},
		{"long nonce", 14, 4, 24},
		{"odd tag", 13, 5, 25},
		{"tag 2", 13, 2, 22},
		{"short dst", 13, 4, 23},
	} {
		_, err := CCMSeal(Software{}, key, make([]byte, tc.nonce), nil, plain, tc.tag, make([]byte, tc.dst))
		if err != hal.ErrInvalidParameter {
			t.Errorf("%s: %v", tc.name, err)
		}
	}
	// Partial overlap between plaintext and output is rejected.
	buf := make([]byte, 40)
	if _, err := CCMSeal(Software{}, key, make([]byte, 13), nil, buf[:20], 4, buf[1:]); err != hal.ErrInvalidParameter {
		t.Errorf("partial overlap: %v", err)
	}
	// A 13-byte nonce leaves a 2-byte length field.
	if _, err := CCMSeal(Software{}, key, make([]byte, 13), nil, make([]byte, 1<<16), 4, make([]byte, 1<<16+4)); err != hal.ErrInvalidParameter {
		t.Errorf("oversized message: %v", err)
	}
	if _, err := CCMOpen(Software{}, key, make([]byte, 13), nil, make([]byte, 3), 4, nil); err != hal.ErrInvalidParameter {
		t.Errorf("ciphertext shorter than tag: %v", err)
	}
}

type failingBlock struct{ after int }

var errEngine = errors.New("engine failure")

func (f *failingBlock) EncryptBlock(key, plain [16]byte) ([16]byte, error) {
	if f.after == 0 {
		return [16]byte{}, errEngine
	}
	f.after--
	return Software{}.EncryptBlock(key, plain)
}

func TestEngineErrorsPropagate(t *testing.T) {
	var key [16]byte
	for after := 0; after < 4; after++ {
		if _, err := CCMSeal(&failingBlock{after}, key, make([]byte, 13), []byte{1}, make([]byte, 20), 4, make([]byte, 24)); err != errEngine {
			t.Errorf("seal after %d blocks: %v", after, err)
		}
		if _, err := CCMOpen(&failingBlock{after}, key, make([]byte, 13), []byte{1}, make([]byte, 24), 4, make([]byte, 20)); err != errEngine {
			t.Errorf("open after %d blocks: %v", after, err)
		}
		if _, err := CMAC(&failingBlock{after}, key, make([]byte, 64)); err != errEngine {
			t.Errorf("cmac after %d blocks: %v", after, err)
		}
	}
}

func TestCMACRFC4493(t *testing.T) {
	key := key16(t, "2b7e151628aed2a6abf7158809cf4f3c")
	msg := unhex(t, "6bc1bee22e409f96e93d7e117393172aae2d8a571e03ac9c9eb76fac45af8e51"+
		"30c81c46a35ce411e5fbc1191a0a52eff69f2445df4f9b17ad2b417be66c3710")
	for _, v := range []struct {
		n    int
		want string
	}{
		{0, "bb1d6929e95937287fa37d129b756746"},
		{16, "070a16b46b4d4144f79bdd9dd04a287c"},
		{40, "dfa66747de9ae63030ca32611497c827"},
		{64, "51f0bebf7e3b9d92fc49741779363cfe"},
	} {
		got, err := CMAC(Software{}, key, msg[:v.n])
		if err != nil || hex.EncodeToString(got[:]) != v.want {
			t.Errorf("len %d: %x %v, want %s", v.n, got, err, v.want)
		}
	}
}

func TestAllocations(t *testing.T) {
	var key [16]byte
	nonce, aad := make([]byte, 13), make([]byte, 26)
	plain, dst := make([]byte, 100), make([]byte, 104)
	if n := testing.AllocsPerRun(10, func() {
		_, _ = CCMSeal(Software{}, key, nonce, aad, plain, 4, dst)
		_, _ = CCMOpen(Software{}, key, nonce, aad, dst, 4, plain)
		_, _ = CMAC(Software{}, key, plain)
	}); n != 0 {
		t.Fatalf("%v allocations per run", n)
	}
}

var ccmVectors = []ccmVector{
	{"RFC 3610 #1", "c0c1c2c3c4c5c6c7c8c9cacbcccdcecf", "00000003020100a0a1a2a3a4a5", "0001020304050607", "08090a0b0c0d0e0f101112131415161718191a1b1c1d1e", 8, "588c979a61c663d2f066d0c2c0f989806d5f6b61dac38417e8d12cfdf926e0"},
	{"RFC 3610 #2", "c0c1c2c3c4c5c6c7c8c9cacbcccdcecf", "00000004030201a0a1a2a3a4a5", "0001020304050607", "08090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f", 8, "72c91a36e135f8cf291ca894085c87e3cc15c439c9e43a3ba091d56e10400916"},
	{"RFC 3610 #3", "c0c1c2c3c4c5c6c7c8c9cacbcccdcecf", "00000005040302a0a1a2a3a4a5", "0001020304050607", "08090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f20", 8, "51b1e5f44a197d1da46b0f8e2d282ae871e838bb64da8596574adaa76fbd9fb0c5"},
	{"RFC 3610 #4", "c0c1c2c3c4c5c6c7c8c9cacbcccdcecf", "00000006050403a0a1a2a3a4a5", "000102030405060708090a0b", "0c0d0e0f101112131415161718191a1b1c1d1e", 8, "a28c6865939a9a79faaa5c4c2a9d4a91cdac8c96c861b9c9e61ef1"},
	{"RFC 3610 #5", "c0c1c2c3c4c5c6c7c8c9cacbcccdcecf", "00000007060504a0a1a2a3a4a5", "000102030405060708090a0b", "0c0d0e0f101112131415161718191a1b1c1d1e1f", 8, "dcf1fb7b5d9e23fb9d4e131253658ad86ebdca3e51e83f077d9c2d93"},
	{"RFC 3610 #6", "c0c1c2c3c4c5c6c7c8c9cacbcccdcecf", "00000008070605a0a1a2a3a4a5", "000102030405060708090a0b", "0c0d0e0f101112131415161718191a1b1c1d1e1f20", 8, "6fc1b011f006568b5171a42d953d469b2570a4bd87405a0443ac91cb94"},
	{"RFC 3610 #7", "c0c1c2c3c4c5c6c7c8c9cacbcccdcecf", "00000009080706a0a1a2a3a4a5", "0001020304050607", "08090a0b0c0d0e0f101112131415161718191a1b1c1d1e", 10, "0135d1b2c95f41d5d1d4fec185d166b8094e999dfed96c048c56602c97acbb7490"},
	{"RFC 3610 #8", "c0c1c2c3c4c5c6c7c8c9cacbcccdcecf", "0000000a090807a0a1a2a3a4a5", "0001020304050607", "08090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f", 10, "7b75399ac0831dd2f0bbd75879a2fd8f6cae6b6cd9b7db24c17b4433f434963f34b4"},
	{"RFC 3610 #9", "c0c1c2c3c4c5c6c7c8c9cacbcccdcecf", "0000000b0a0908a0a1a2a3a4a5", "0001020304050607", "08090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f20", 10, "82531a60cc24945a4b8279181ab5c84df21ce7f9b73f42e197ea9c07e56b5eb17e5f4e"},
	{"RFC 3610 #10", "c0c1c2c3c4c5c6c7c8c9cacbcccdcecf", "0000000c0b0a09a0a1a2a3a4a5", "000102030405060708090a0b", "0c0d0e0f101112131415161718191a1b1c1d1e", 10, "07342594157785152b074098330abb141b947b566aa9406b4d999988dd"},
	{"RFC 3610 #11", "c0c1c2c3c4c5c6c7c8c9cacbcccdcecf", "0000000d0c0b0aa0a1a2a3a4a5", "000102030405060708090a0b", "0c0d0e0f101112131415161718191a1b1c1d1e1f", 10, "676bb20380b0e301e8ab79590a396da78b834934f53aa2e9107a8b6c022c"},
	{"RFC 3610 #12", "c0c1c2c3c4c5c6c7c8c9cacbcccdcecf", "0000000e0d0c0ba0a1a2a3a4a5", "000102030405060708090a0b", "0c0d0e0f101112131415161718191a1b1c1d1e1f20", 10, "c0ffa0d6f05bdb67f24d43a4338d2aa4bed7b20e43cd1aa31662e7ad65d6db"},
	{"RFC 3610 #13", "d7828d13b2b0bdc325a76236df93cc6b", "00412b4ea9cdbe3c9696766cfa", "0be1a88bace018b1", "08e8cf97d820ea258460e96ad9cf5289054d895ceac47c", 8, "4cb97f86a2a4689a877947ab8091ef5386a6ffbdd080f8e78cf7cb0cddd7b3"},
	{"RFC 3610 #14", "d7828d13b2b0bdc325a76236df93cc6b", "0033568ef7b2633c9696766cfa", "63018f76dc8a1bcb", "9020ea6f91bdd85afa0039ba4baff9bfb79c7028949cd0ec", 8, "4ccb1e7ca981befaa0726c55d378061298c85c92814abc33c52ee81d7d77c08a"},
	{"RFC 3610 #15", "d7828d13b2b0bdc325a76236df93cc6b", "00103fe41336713c9696766cfa", "aa6cfa36cae86b40", "b916e0eacc1c00d7dcec68ec0b3bbb1a02de8a2d1aa346132e", 8, "b1d23a2220ddc0ac900d9aa03c61fcf4a559a4417767089708a776796edb723506"},
	{"RFC 3610 #16", "d7828d13b2b0bdc325a76236df93cc6b", "00764c63b8058e3c9696766cfa", "d0d0735c531e1becf049c244", "12daac5630efa5396f770ce1a66b21f7b2101c", 8, "14d253c3967b70609b7cbb7c499160283245269a6f49975bcadeaf"},
	{"RFC 3610 #17", "d7828d13b2b0bdc325a76236df93cc6b", "00f8b678094e3b3c9696766cfa", "77b60f011c03e1525899bcae", "e88b6a46c78d63e52eb8c546efb5de6f75e9cc0d", 8, "5545ff1a085ee2efbf52b2e04bee1e2336c73e3f762c0c7744fe7e3c"},
	{"RFC 3610 #18", "d7828d13b2b0bdc325a76236df93cc6b", "00d560912d3f703c9696766cfa", "cd9044d2b71fdb8120ea60c0", "6435acbafb11a82e2f071d7ca4a5ebd93a803ba87f", 8, "009769ecabdf48625594c59251e6035722675e04c847099e5ae0704551"},
	{"RFC 3610 #19", "d7828d13b2b0bdc325a76236df93cc6b", "0042fff8f1951c3c9696766cfa", "d85bc7e69f944fb8", "8a19b950bcf71a018e5e6701c91787659809d67dbedd18", 10, "bc218daa947427b6db386a99ac1aef23ade0b52939cb6a637cf9bec2408897c6ba"},
	{"RFC 3610 #20", "d7828d13b2b0bdc325a76236df93cc6b", "00920f40e56cdc3c9696766cfa", "74a0ebc9069f5b37", "1761433c37c5a35fc1f39f406302eb907c6163be38c98437", 10, "5810e6fd25874022e80361a478e3e9cf484ab04f447efff6f0a477cc2fc9bf548944"},
	{"RFC 3610 #21", "d7828d13b2b0bdc325a76236df93cc6b", "0027ca0c7120bc3c9696766cfa", "44a3aa3aae6475ca", "a434a8e58500c6e41530538862d686ea9e81301b5ae4226bfa", 10, "f2beed7bc5098e83feb5b31608f8e29c38819a89c8e776f1544d4151a4ed3a8b87b9ce"},
	{"RFC 3610 #22", "d7828d13b2b0bdc325a76236df93cc6b", "005b8ccbcd9af83c9696766cfa", "ec46bb63b02520c33c49fd70", "b96b49e21d621741632875db7f6c9243d2d7c2", 10, "31d750a09da3ed7fddd49a2032aabf17ec8ebf7d22c8088c666be5c197"},
	{"RFC 3610 #23", "d7828d13b2b0bdc325a76236df93cc6b", "003ebe94044b9a3c9696766cfa", "47a65ac78b3d594227e85e71", "e2fcfbb880442c731bf95167c8ffd7895e337076", 10, "e882f1dbd38ce3eda7c23f04dd65071eb41342acdf7e00dccec7ae52987d"},
	{"RFC 3610 #24", "d7828d13b2b0bdc325a76236df93cc6b", "008d493b30ae8b3c9696766cfa", "6e37a6ef546d955d34ab6059", "abf21c0b02feb88f856df4a37381bce3cc128517d4", 10, "f32905b88a641b04b9c9ffb58cc390900f3da12ab16dce9e82efa16da62059"},
	{"SP 800-38C C.1", "404142434445464748494a4b4c4d4e4f", "10111213141516", "0001020304050607", "20212223", 4, "7162015b4dac255d"},
	{"SP 800-38C C.2", "404142434445464748494a4b4c4d4e4f", "1011121314151617", "000102030405060708090a0b0c0d0e0f", "202122232425262728292a2b2c2d2e2f", 6, "d2a1f0e051ea5f62081a7792073d593d1fc64fbfaccd"},
	{"SP 800-38C C.3", "404142434445464748494a4b4c4d4e4f", "101112131415161718191a1b", "000102030405060708090a0b0c0d0e0f10111213", "202122232425262728292a2b2c2d2e2f3031323334353637", 8, "e3b201a9f5b71a7a9b1ceaeccd97e70b6176aad9a4428aa5484392fbc1b09951"},
	{"random #0 n=7 m=0", "697652f943f349ab5f7789e84610a5b4", "ed20e25e1081a2", "0f36e0c55ce3f6ad6c272488a47def", "81", 0, "2a"},
	{"random #1 n=8 m=4", "681a4f2545fee4ae5ed76d50a12ad1ff", "36ece99599a54fb1", "5bd19f62a46010f12fef997cacf1dcd658309ed989ffd213a3f712faf4190f82a52c9d8f2b22c368", "232572944c75c4dc62b0817ececf8c9670", 4, "dc77f1a6b12fefd0dd9222fdb6992947b7bd531aab"},
	{"random #2 n=9 m=6", "f8cbe509713a676a59af64ec7a8c69f9", "911c827649b2d9e9a9", "20f97444c4a2f4868b8b5777757725b1a3fc40598467838e36a97fe87fb65908b53c5b9bffec17b0", "", 6, "11fb809eb491"},
	{"random #3 n=10 m=8", "a4b09cdd81f1aefca89a8cdfbad5f3dd", "8fcb1d0f810e63b867b4", "b966d31995233032529179236367848fe94d2fb8c24fb812e4993866969fe825bc45bb8f8715adc4", "ffd20e5d13bf7183bcd2ce8957d6997cd7c835df517d08960b52f618e8fb960c9b50bb2d6b6c76078a84ceeaf2056cdf080f0fc206e47dfead6381fcf7669de697f0bf373699f6b7729fd5a8feedf8cef7fd7bda50e50c2065c22c3f02a4add00961e946", 8, "e530be1df2c51a07280a4bea685e251524d22351ad8a917ea066b62c07331ea2882147c153dc6fbcecc35fe7774cd453a9ddab8d82598d711b10d4dd07fa55fc6f2f732ce054a8d05cce62c3bc71dd0d1923b11cdff8e916aa0039e9415cc623a391ce2959b413cadf2ead2f"},
	{"random #4 n=11 m=10", "454066f629f084116c94c78fe6481d8e", "32ab71e54f9a9f1eff331b", "e989bb67be43e2bd66975694e04e3af64d", "", 10, "b81d63cffe6e92c52933"},
	{"random #5 n=12 m=12", "124404b75cdc69e3d94dca96090f07dc", "ccb682a58e1d5448974cdd54", "fc668cd9b87ef1e1e773f5700ad303560215a1fb053c151f1feca83470d9", "", 12, "3b983292fcea1912560c8d79"},
	{"random #6 n=13 m=14", "3a6639084a46c0b786281cc5e7606495", "72b9335cb11932d137cfb0274c", "bb", "bbc37e7ae86e134bd365c7a0390acfe020aefe52d4e2dc350d1257ebfbcc3831f1c43f0f799c5b354a629bf0f7bdf20c99cd3127cfee3719cf4a6f390e7e9db323e0d7011e43bb51f9bfc81022045e678adf97983c56a16f3c41942259de28de08249f46", 14, "9eee02fa907c095334dc286232ebc986188ace84c1036ac69eed047ac95396c36557082eccaaf47bcc3bc5d7f17e3dc8b25644d60a33c3f0180d71f5d8e7e595f5e8f798c9f1a803de1086515fdfecb0dd5144d7ae57f77c9f6e806c2f16710d6a17b992b345d07f0fa5a531b2444fa56a88"},
	{"random #7 n=7 m=16", "1f077597a3172708ac4316245f893702", "afc6aa14bd825b", "25", "87", 16, "e1e87f1489fa4a8c39274bef1700c5e6f6"},
	{"random #8 n=8 m=0", "c4c8931a92ca524a769a6a4ad4fc8f12", "a0a7042e8e000a8b", "9dd518e90c5c565b54e512e44f68ebae0ba8aab9315d7e6c0fc85e5cacae32f7c0a940882110827d", "ef4d68f287b99e9cdda605e714362d1e", 0, "a2d3cb7901fff011a5422177779d529d"},
	{"random #9 n=9 m=4", "7c59292943246a288ab8f77425874018", "df0505a73acc240fe2", "a29d5fc60b2c3eb35725168e2a87135466dc089f6011d409af2136b6a4b27d0e0f1c201262041dd9", "", 4, "35570ce5"},
	{"random #10 n=10 m=6", "10deb8d302f45863ff5296cb8d2ccb53", "5b672ec793c48d010ea2", "93dab27cab955d1ad8b1730cb5f48bd0732527a2667207348847b260328fd5390d8dde27ad1574cf", "e4abd48fb860d0acc024cea5174422618c", 6, "d2cda690f28daa93c7d1c35014cdbf8e0443870368f7f4"},
	{"random #11 n=11 m=8", "c8eab7e8a89e4772259daed07a30a56b", "e89e4d0f790d94df8ae87d", "dc5d11aa4a707f8fa03f59a057722f0f8f", "2a3c914c54a62673d8ae8fa9b8b848427e1fdef8599a5c56da1f728f38aaacb9eaf57d548e804f868f984a53389e196c6f911acde869e1a57ac7f16da53bb3e2f76c7028289c654f81d7c17ee984d472363d52bf74d69ed3747faa6663c3098c5261edae", 8, "ef96c4aa52220c09d98a62aba51efbc0e91b01993411af6e094d6b837cbdc6c9a673d2869654abce0bc14cb5b0654675b5c782a0fd2e22782485db6ddf2c591daf0fea97f6230e3623e437c0589610851266a8989273a47cc57b7fd3883e514e382fa5bb60e7aed83891484d"},
	{"random #12 n=12 m=10", "41e2757f719b76141ea4b4bab0486b68", "68581a8f0abdaea12141f985", "b8cbfd44ad9653885b5d27a9bc7c30b3", "825f0c27050c1cefe2747d9a54df0bd228", 10, "e1c1e437e78e7bee9963f9bb940b2ce49730f86fc7d1dfb42794f5"},
	{"random #13 n=13 m=12", "cc501fba679672ea915cce3ca8f16ebb", "7ee8be6d719bdbad7c1313c848", "94", "0f43b958714a58b83bca18cc80e28267", 12, "45f245133008225bd032ac8433c0df565e990385d3a3aaad834c7cb9"},
	{"random #14 n=7 m=14", "b6eea3eb21f34157df206feba05258f9", "e695a3616edab7", "e3edf6499f54c9e27dabc900fea565", "1f", 14, "b0101df3dc6d6cf5b580339280ba62"},
	{"random #15 n=8 m=16", "6730fc9881834ef317c6d0a291884cd5", "5db742d964151e5b", "76e74360502630d6b2359a8f6fa79d62d67c0405688eb96a21d9069affe1", "6b4e4737cc1446a6614d1a035525c0", 16, "d0a557785c7d41a1baf62979a36a84f73303fb7ae1b2a7611b96dd79320b95"},
	{"random #16 n=9 m=0", "168c782c56aab902fa67d6402530bfc3", "4cfef292c15bef8d1a", "d97f911a619bdf4b7c538659e173cc2724", "eb550c26c8db87a7678a05a9ff3c0f9ea8", 0, "556d6359d8c908d1092fc8c6b3501718ba"},
	{"random #17 n=10 m=4", "df71c1505e25afa23b4cbc7779d661e7", "d2c85fd80ddf02820366", "2f1b05e5f601ab6a163b23e5b4c9e7", "c1df255e8fd9959198e8255dbd893cea700d61b975fa1c8caa43d5cca6009acdbc385062cc79276dc03502fcbe09e936386506c201a25097dcd2d714103818e55bed674bae04073a3c4247f8ef6b6b3c37aac2545c418503fb7642390e5892e4b7e604ae", 4, "fc88c618d5a7dc4a50eb0de176b32f8764371e1594da6fa9c6650b4c51107d1985f7a4f4f99488f7062109f8c457028d2134f6a1befa50bcd21cd765c74e398c702ddc9496c317bb933a5907c63e27043b4480e8fc5ea37cc9210bcadc9a57848857167d26834573"},
	{"random #18 n=11 m=6", "87f70aeae5e7ab8812b516357694f80e", "617a1e0121c9d208844d40", "70b621c66ba8e7e30cbe493e1cce7e272a7cd873485ae35e741ed13144ed8a709e9081d16e49627a", "00", 6, "dbf438cc19cb6e"},
	{"random #19 n=12 m=8", "0cd7b134e96b7b5b54904b86fe8e8031", "707d20173ade764cdc4adec3", "14", "84", 8, "2e688716360c888b0c"},
	{"random #20 n=13 m=10", "a24fceef570da001b2564ff9415e1ee8", "c55a9d24903ba4ab2a1c405246", "9a074c2be552f21362cd7d61186fabd150", "", 10, "0322672694d018755191"},
	{"random #21 n=7 m=12", "07f9fc3be3fd45e7a107725171d88f86", "6ca414d9fcfc40", "", "", 12, "31c84bd2562af32ca6e6cc30"},
	{"random #22 n=8 m=14", "bbc5e770366ea31efbeaae6e6fe87d8a", "5382361c8f6cae20", "549ad9dd4c2403ca42de3fd4add1ff37", "d126de3fd3631b15d6437fd81a963bb415", 14, "b0c8cc4803db6e7bb0b7c15a7017c7edca9f787998ce870ee41ca7c0fa0531"},
	{"random #23 n=9 m=16", "97bd5c01e49bb3583bad793a55325d2d", "0c867c7016c8a2db10", "7e15d4f8434bd74fdc8a09f42d810fba1e", "", 16, "60f458dfad44b0cb4028842d83c6034e"},
	{"random #24 n=10 m=0", "a784eef563edc1805cdd1fd09aafe6f4", "b3f6ffb2bb33a381e812", "185f494271e2b25861a3aae19e24e6", "7fd3cdbe780f120f89d29fb30d3da9f384a133516585d0689add8d9a5eef31a922be99220c872cdd68f784d1cc0d24f74c37ca495abbf2972a089dc14a9d818b2e78eee1af07974c04a121ae9a52d2b1ec6c09f2a3b50c3e0f5c0e7fcbb55a79f518d98f", 0, "01df2cbd21f43655477976665fa8593b61c902378e861c332744d30652235c95eb43d344c548ca244fe61ea16c0cd04e9af07e760c852f3b82202b33a7f4ed7d385223c5e144c9a33791abc1d4d101f5e89903239350fa3e60ca9b4ad31d75191c7f75f8"},
	{"random #25 n=11 m=4", "38d53f8e30e7fe39fa9572982d8a33c4", "8a68bd2185288211859e7b", "91411e9097e0baea914b951445c305b7ef", "6d2f17a8dd3d55e62b3261ac7b87e1", 4, "82e3b2085e165d0173d45cf421870650840b3b"},
	{"random #26 n=12 m=6", "d1c3dd3c014b30c0fc8f4d63f3e34515", "62312878d28d2293bee44267", "94dc17fe7796caf31c1a43ae84ba6225cd", "1026f453bdee1dabbbb7d0eeabf3eaed", 6, "486cb50c6a5d5030bc738d2efe2936086875b93a0f50"},
	{"random #27 n=13 m=8", "494395f594df01cd4569b919a2a84c26", "282560491e6b5bd976a475d8fd", "4d3a92e1d31f9cb0876fe51988180efcd1cd6a457d4c36c50ac229b3e115083b03ba02536a39cdf1", "a7dea6b75047b278587511f6b5f8b5f758026a02eae598013aab8b16391fe18188", 8, "20e90b8ef339156b82f3b65c42aa2f21508bd9b81fa66746829781139646a2393b748ba040d74aeb1e"},
}
