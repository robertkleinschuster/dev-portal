// PTAppCell - one app in the catalog: icon, name, version and date, where it stands on this device and
// the user's other devices, and its button (install, update, current).
#import <UIKit/UIKit.h>
#import "PTCatalog.h"
#import "PTActionButton.h"

NS_ASSUME_NONNULL_BEGIN

@interface PTAppCell : UITableViewCell
@property (nonatomic, readonly) PTActionButton *action;
// `catalog` says which device is this one and names the others
- (void)showApp:(PTApp *)app in:(PTCatalog *)catalog;
// the status line: this device's state, else how many of the reporting devices run the published build
+ (NSAttributedString *)statusOf:(PTApp *)app in:(PTCatalog *)catalog font:(UIFont *)font;
@end

NS_ASSUME_NONNULL_END
