// PTCatalogScreen - the tab "Apps": every published app, the updates for this device first with
// "Alle aktualisieren", the Portal's own notices (its update, its profile running out), the offer of
// notifications, and one calm line about the connection. Pull to refresh.
#import <UIKit/UIKit.h>

NS_ASSUME_NONNULL_BEGIN

@interface PTCatalogScreen : UITableViewController
// opens an app's page (a tapped notification, a launch argument)
- (void)openApp:(NSString *)bundle animated:(BOOL)animated;
@end

NS_ASSUME_NONNULL_END
