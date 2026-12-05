// PTState - what the app knows about the portal, for every screen: the catalog, the profile, whether the
// portal answered, and the app's own update (it updates itself through the portal like every app).
//
// A refresh first reports this app's own build (its update check, GET api/apps/<own bundle>?installed=):
// that makes this device known to the portal, so the catalog that follows says which apps this device
// runs. Answers that decide nothing (offline, not ready, unexpected) keep what was there - the last
// catalog stays on screen with its time - and are asked again after 1, 2, 4 ... at most 60 s, only
// while `active` (the app in front). One refresh at a time. Main thread.
//
// Foundation only (unit-tested on the Mac with a transport of their own).
#import "PTPortal.h"
#import "PTCache.h"

#pragma clang assume_nonnull begin

extern NSString *const PTStateChanged;   // NSNotificationName: not in the 10.9 SDK

typedef NS_ENUM(NSInteger, PTLink) {
    PTLinkOff,         // no portal configured in this build (Info.plist DevPortalURL)
    PTLinkUnknown,     // not asked yet
    PTLinkLive,        // the latest answer was the portal's catalog
    PTLinkOffline,     // the portal can't be reached (the catalog shown is the last one, if any)
    PTLinkNotReady,    // the portal is still checking who this device is
    PTLinkRefused,     // the portal refuses this device (`refusal`)
    PTLinkUnexpected,  // the portal answered something else (e.g. an older portal)
};

@interface PTState : NSObject
// from the main bundle: DevPortalURL, the bundle id, CFBundleVersion
+ (instancetype)shared;
- (instancetype)initWithPortal:(nullable NSURL *)portal bundle:(NSString *)bundle build:(NSString *)build cache:(PTCache *)cache;
- (instancetype)init NS_UNAVAILABLE;

@property (nonatomic, readonly, nullable) PTPortal *portal;
@property (nonatomic, readonly) DPUpdateCheck *selfCheck;      // this app's own update
@property (nonatomic, readonly) PTCache *cache;

@property (nonatomic, readonly) PTLink link;
@property (nonatomic, readonly, copy, nullable) NSString *refusal;   // Refused: the portal's words
@property (nonatomic, readonly, nullable) PTCatalog *catalog;  // the latest (live or kept)
@property (nonatomic, readonly, nullable) NSDate *catalogAt;   // when it was fetched
@property (nonatomic, readonly, nullable) PTProfile *profile;
@property (nonatomic, readonly) BOOL loading;                  // a refresh is on its way

// the app is in front: retries run only then; becoming active doesn't refresh by itself
@property (nonatomic) BOOL active;
// ask now (a waiting retry is dropped); nothing while a refresh is on its way
- (void)refresh;
// the time before the n-th retry in a row (n from 0): 1, 2, 4 ... at most 60 s
+ (NSTimeInterval)retryDelay:(NSUInteger)n;
@end

#pragma clang assume_nonnull end
