// PTPortal - the portal's catalog API (docs/api.md "Catalog"): GET api/apps and GET api/profile, and
// what each answer means. Every route answers 403 {"code": "not_allowed", "message"} for a device that
// may not use the portal and 503 {"code": "not_ready"} while the portal can't tell yet - the same rules
// as the update check (DPUpdateCheck.h).
//
// Foundation only (unit-tested on the Mac with a transport of their own).
#import "DPUpdateCheck.h"
#import "PTCatalog.h"
#import "PTProfile.h"

#pragma clang assume_nonnull begin

typedef NS_ENUM(NSInteger, PTOutcome) {
    PTOutcomeOK,          // the object is there
    PTOutcomeRefused,     // 403 not_allowed: `message` (German, the portal's words) - the only real "no"
    PTOutcomeNotReady,    // 503 not_ready: ask again shortly
    PTOutcomeOffline,     // no HTTP answer (no network, the portal or the tailnet not reachable)
    PTOutcomeUnexpected,  // an answer no portal gives (an older portal without the route, a proxy, ...)
};

@interface PTAnswer : NSObject
+ (instancetype)answerWithStatus:(NSInteger)status body:(nullable NSData *)body error:(nullable NSError *)error;
@property (nonatomic, readonly) PTOutcome outcome;
@property (nonatomic, readonly, nullable) id json;            // the body, parsed (OK only)
@property (nonatomic, readonly, copy, nullable) NSData *body; // the body as it came (OK only; kept for the offline copy)
@property (nonatomic, readonly, copy, nullable) NSString *message;   // Refused: the portal's words
@end

@interface PTPortal : NSObject
// `base`: the portal's URL (https, ending in "/"); nil when unusable
- (nullable instancetype)initWithBase:(nullable NSURL *)base;
- (instancetype)init NS_UNAVAILABLE;
@property (nonatomic, readonly) NSURL *base;
// the transport (tests put their own); default: an ephemeral NSURLSession, 30-s timeout, answers on the main queue
@property (nonatomic, copy) DPFetch fetch;

// GET api/apps: `catalog` when the answer is OK and well-formed (else the outcome says why)
- (void)loadCatalog:(void (^)(PTAnswer *answer, PTCatalog *_Nullable catalog))done;
// GET api/profile
- (void)loadProfile:(void (^)(PTAnswer *answer, PTProfile *_Nullable profile))done;
@end

#pragma clang assume_nonnull end
