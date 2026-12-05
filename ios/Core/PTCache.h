// PTCache - what the app keeps between launches, in Application Support/Portal (excluded from backups):
// the last catalog and profile answers as the portal sent them (shown while the portal can't be reached,
// with their time) and the known builds (PTNews). Files are written whole and renamed into place, so a
// reader sees the old or the new one. Foundation only (unit-tested on the Mac with a folder of its own).
#import "PTCatalog.h"
#import "PTProfile.h"

#pragma clang assume_nonnull begin

@interface PTCache : NSObject
// the app's folder (Application Support/Portal)
+ (instancetype)shared;
- (instancetype)initWithDirectory:(NSURL *)dir;
- (instancetype)init NS_UNAVAILABLE;

- (void)keepCatalog:(NSData *)body at:(NSDate *)at;
- (nullable PTCatalog *)catalog;
@property (nonatomic, readonly, nullable) NSDate *catalogAt;   // when it was fetched (nil without one)

- (void)keepProfile:(NSData *)body at:(NSDate *)at;
- (nullable PTProfile *)profile;

// bundle id -> build (PTNews); nil until set once
@property (nonatomic, copy, nullable) NSDictionary *known;
@end

#pragma clang assume_nonnull end
