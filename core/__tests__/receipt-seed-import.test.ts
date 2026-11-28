// Ed25519 seed import (issue #45): the private key is imported from its 32-byte
// seed as RFC 8410 PKCS#8 DER, so the runtime derives the RFC 8032 public key
// itself. Node 26 rejected the previous JWK import (seed as both `d` and `x`).
// These anchors are independent of the Go golden vectors.
import { describe, expect, it } from "vitest";

import { NodeSeedSigner, ReceiptError } from "../receipt.js";

const hex = (bytes: Uint8Array): string => Buffer.from(bytes).toString("hex");

describe("Ed25519 seed import (RFC 8410 PKCS#8)", () => {
	it("derives the RFC 8032 test vector 1 public key from its seed", () => {
		// RFC 8032 section 7.1, TEST 1.
		const seed = Buffer.from("9d61b19deffd5a60ba844af492ec2cc44449c5697b326919703bac031cae7f60", "hex");
		const signer = new NodeSeedSigner(seed);
		expect(hex(signer.publicKey)).toBe("d75a980182b10ab7d54bfed3c964073a0ee172f3daa62325af021a68f707511a");
	});

	it.each([0, 31, 33, 64])("rejects a %i-byte seed with RECEIPT_INVALID before any import", (length) => {
		let caught: unknown;
		try {
			new NodeSeedSigner(new Uint8Array(length));
		} catch (error) {
			caught = error;
		}
		expect(caught).toBeInstanceOf(ReceiptError);
		expect((caught as ReceiptError).code).toBe("RECEIPT_INVALID");
		expect((caught as ReceiptError).message).toBe(`ed25519 seed must be exactly 32 bytes, got ${length}`);
	});
});
