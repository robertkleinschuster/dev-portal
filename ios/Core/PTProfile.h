// PTProfile - the development profile the builds are signed with (GET <portal>api/profile, docs/api.md):
// the account's iOS devices, which apps' current builds name each, and when the profile and the signing
// certificate run out (after that the builds no longer launch).
//
// Foundation only (unit-tested on the Mac).
#import <Foundation/Foundation.h>

#pragma clang assume_nonnull begin

@interface PTProfileDevice : NSObject
@property (nonatomic, readonly, copy) NSString *name;        // as registered with Apple
@property (nonatomic, readonly, copy) NSString *udid;
@property (nonatomic, readonly, copy) NSString *model;       // Apple's marketing name ("iPad (10th generation)"; "" when unknown)
@property (nonatomic, readonly) BOOL pad;                    // class IPAD (else an iPhone or iPod)
@property (nonatomic, readonly, copy, nullable) NSString *tailnet;   // its tailnet name, when it enrolled through the portal
@property (nonatomic, readonly) NSArray *apps;               // bundle ids whose current build runs on it
@end

@interface PTProfile : NSObject
+ (nullable instancetype)profileWithJSON:(nullable id)json;
@property (nonatomic, readonly, nullable) NSDate *expires;       // earliest end of the current builds' profiles
@property (nonatomic, readonly, nullable) NSDate *certExpires;   // ... and of their signing certificate
@property (nonatomic, readonly, nullable) NSDate *updated;       // when the portal last read the devices from Apple
@property (nonatomic, readonly) NSArray *devices;                // PTProfileDevice
// the earlier of expires and certExpires (nil when neither is known)
@property (nonatomic, readonly, nullable) NSDate *runsOut;
@end

#pragma clang assume_nonnull end
