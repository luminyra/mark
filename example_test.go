package mark_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"uuid"

	"github.com/luminyra/mark"
)

type Payment struct{}

func (Payment) Prefix() string { return "pay" }

type User struct{}

func (User) Prefix() string { return "user" }

type (
	PaymentID = mark.ID[Payment]
	UserID    = mark.ID[User]
)

func Example() {
	// A typed ID, as it arrives in a request.
	id, err := mark.Parse[Payment]("pay_01h455vb4pex5vsknk084sn02q")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(id, id.Time().UTC().Format("2006-01-02"))
	_, err = mark.Parse[User](id.String())
	fmt.Println(err)

	// A code, as somebody types it.
	pickup := mark.CodeFormat{Symbols: 8, Group: 4}
	code, err := pickup.Parse("7zqk m3xo")
	fmt.Println(code, err)

	// Public texts for the sequential IDs 1 to 3.
	orders, err := mark.NewScrambler([]byte("an example key, not for real use"), "orders", 64)
	if err != nil {
		log.Fatal(err)
	}
	for n := range int64(3) {
		text, _ := orders.Encode(n + 1)
		back, _ := orders.Decode(text)
		fmt.Println(text, back)
	}

	// A check digit.
	number, _ := mark.WithVerhoeff("20261223")
	fmt.Println(number, mark.VerifyVerhoeff(number), mark.VerifyVerhoeff("202612320"))
	// Output:
	// pay_01h455vb4pex5vsknk084sn02q 2023-06-30
	// mark: wrong ID prefix: got "pay", want "user"
	// 7ZQK-M3X0 <nil>
	// 283gd396d4a40 1
	// bt4wsc7v8jfk1 2
	// 19a7hzv5mv5zy 3
	// 202612239 <nil> mark: check digit or symbol does not match
}

func ExampleNew() {
	id := mark.New[Payment]()
	again, err := mark.Parse[Payment](id.String())
	fmt.Println(strings.HasPrefix(id.String(), "pay_"), len(id.String()), again == id, err)
	// Output:
	// true 30 true <nil>
}

func ExampleParse() {
	for _, text := range []string{
		"pay_01h455vb4pex5vsknk084sn02q",
		"user_01h455vb4pex5vsknk084sn02q",
		"PAY_01H455VB4PEX5VSKNK084SN02Q",
	} {
		_, err := mark.Parse[Payment](text)
		switch {
		case errors.Is(err, mark.ErrPrefix):
			fmt.Println("an ID of something else:", err)
		case err != nil:
			fmt.Println("not an ID:", err)
		default:
			fmt.Println("a payment ID")
		}
	}
	// Output:
	// a payment ID
	// an ID of something else: mark: wrong ID prefix: got "user", want "pay"
	// not an ID: mark: invalid syntax: malformed TypeID prefix
}

func ExampleID_json() {
	type Receipt struct {
		Payment PaymentID `json:"payment"`
		Payer   UserID    `json:"payer,omitzero"`
	}
	r := Receipt{Payment: mark.MustParse[Payment]("pay_01h455vb4pex5vsknk084sn02q")}
	b, _ := json.Marshal(r)
	fmt.Println(string(b))

	err := json.Unmarshal([]byte(`{"payer": "pay_01h455vb4pex5vsknk084sn02q"}`), &r)
	fmt.Println(err)

	err = json.Unmarshal([]byte(`{"payment": ""}`), &r)
	fmt.Println(r.Payment.IsZero(), err)
	// Output:
	// {"payment":"pay_01h455vb4pex5vsknk084sn02q"}
	// mark: wrong ID prefix: got "pay", want "user"
	// true <nil>
}

func ExampleFromUUID() {
	u := uuid.MustParse("01890a5d-ac96-774b-bcce-b302099a8057")
	id := mark.FromUUID[Payment](u)
	fmt.Println(id)
	fmt.Println(id.UUID())
	// Output:
	// pay_01h455vb4pex5vsknk084sn02q
	// 01890a5d-ac96-774b-bcce-b302099a8057
}

func ExampleDecodeTypeID() {
	prefix, u, err := mark.DecodeTypeID("pay_01h455vb4pex5vsknk084sn02q")
	fmt.Println(prefix, u, err)

	text, err := mark.EncodeTypeID("refund", u)
	fmt.Println(text, err)
	// Output:
	// pay 01890a5d-ac96-774b-bcce-b302099a8057 <nil>
	// refund_01h455vb4pex5vsknk084sn02q <nil>
}

func ExampleCodeFormat() {
	invite := mark.CodeFormat{Symbols: 10, Group: 5, Check: true}
	fmt.Println(invite.Bits(), "random bits,", len(invite.New()), "characters")

	for _, typed := range []string{"7ZQKM-3XA9R-G", "7zqkm 3xa9r g", "7ZQKM-3AX9R-G", "7ZQKM"} {
		code, err := invite.Parse(typed)
		fmt.Printf("%q %v\n", code, err)
	}
	// Output:
	// 50 random bits, 13 characters
	// "7ZQKM-3XA9R-G" <nil>
	// "7ZQKM-3XA9R-G" <nil>
	// "" mark: check digit or symbol does not match
	// "" mark: invalid syntax: a code has 11 symbols, got 5
}

func ExampleScrambler() {
	invoices, err := mark.NewScrambler([]byte("an example key, not for real use"), "invoices", 40)
	if err != nil {
		log.Fatal(err)
	}
	for _, id := range []int64{1, 2, 3, 1 << 40} {
		text, err := invoices.Encode(id)
		fmt.Printf("%q %v\n", text, err)
	}
	// Output:
	// "znsr7mxg" <nil>
	// "4zw1nqwy" <nil>
	// "a7a9qg4v" <nil>
	// "" mark: ID out of range: the scrambler takes IDs of 40 bits
}

func ExampleWithLuhn() {
	number, err := mark.WithLuhn("7992739871")
	fmt.Println(number, err)
	fmt.Println(mark.VerifyLuhn("79927398713"))
	fmt.Println(mark.VerifyLuhn("79927398731"))
	fmt.Println(mark.VerifyLuhn("7992-7398-713"))
	// Output:
	// 79927398713 <nil>
	// <nil>
	// mark: check digit or symbol does not match
	// mark: invalid syntax: character 5 is not a digit
}
