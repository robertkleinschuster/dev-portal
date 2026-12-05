// PTNews - which builds are news since the app last knew the catalog: what a notification announces.
//
// `known` is bundle id -> build of the catalog as the app last knew it (shown in front, or checked in
// the background). A build is news when its app is new or its build differs from the known one - unless
// this device already reports that build (it was installed some other way). With no known catalog at all
// (the first run) nothing is news: the first catalog is the baseline, not a flood of announcements.
//
// The same reading serves the background refresh now and a push later (a push only says "look now").
// Foundation only (unit-tested on the Mac).
#import "PTCatalog.h"

#pragma clang assume_nonnull begin

@interface PTNewsItem : NSObject
@property (nonatomic, readonly) PTApp *app;
@property (nonatomic, readonly) BOOL newApp;      // not in the known catalog at all
@property (nonatomic, readonly) BOOL installed;   // this device runs another build of it (an update for it)
@end

@interface PTNews : NSObject
// the news in `catalog` against `known` (nil = no known catalog: none)
+ (NSArray *)newsIn:(PTCatalog *)catalog known:(nullable NSDictionary *)known;   // PTNewsItem, catalog order
// the catalog as `known` for the next time
+ (NSDictionary *)knownOf:(PTCatalog *)catalog;
@end

#pragma clang assume_nonnull end
