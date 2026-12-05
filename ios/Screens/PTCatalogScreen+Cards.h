// PTCatalogScreen+Cards - the notices above the catalog and the header of the updates:
// - the Portal's own update (DPNotice: once per build and launch; never while "Alle aktualisieren" runs);
// - its profile running out (DPNotice: from 30 days before, unless an update is the way out);
// - "Alle aktualisieren" in progress (PTInstaller's queue) with "Abbrechen";
// - the offer of notifications, once the catalog shows apps (PTNotifications.shouldOffer).
#import "PTCatalogScreen.h"
#import "PTCardCell.h"

NS_ASSUME_NONNULL_BEGIN

@interface PTCatalogScreen (Cards)
// the cards to show now (identifiers, in order)
- (NSArray *)cards;
- (void)fillCard:(PTCardCell *)cell with:(NSString *)card;
// "Updates für dieses Gerät" with "Alle aktualisieren"
- (UIView *)updatesHeader:(NSUInteger)count;
@end

NS_ASSUME_NONNULL_END
