// PTJSON - reading the portal's JSON (docs/api.md) strictly: a value of the wrong type is absent, never
// coerced. Foundation only; builds against the Mac's 10.9 SDK too (unit tests), so no lightweight
// generics and nothing newer than 10.9 (no NSISO8601DateFormatter).
#import <Foundation/Foundation.h>

#pragma clang assume_nonnull begin

// a non-empty string, else nil
NSString *_Nullable PTStr(id _Nullable v);
// a dictionary, else nil
NSDictionary *_Nullable PTDict(id _Nullable v);
// an array, else an empty one
NSArray *PTArray(id _Nullable v);
// an https URL (or, with `scheme`, that scheme) from a string, else nil
NSURL *_Nullable PTURL(id _Nullable v, NSString *_Nullable scheme);
// RFC 3339 as Go writes time.Time ("2026-12-05T21:08:26Z", "...26.123456789+01:00"); nil when it isn't
// one, and for Go's zero time (year 1: "never set")
NSDate *_Nullable PTDate(id _Nullable v);

#pragma clang assume_nonnull end
