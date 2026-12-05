// PTAppHeader - the top of an app's page: the large icon, name, version and date, the button and where the
// app stands on this device.
#import <UIKit/UIKit.h>
#import "PTCatalog.h"
#import "PTActionButton.h"

NS_ASSUME_NONNULL_BEGIN

@interface PTAppHeader : UIView
@property (nonatomic, readonly) PTActionButton *action;
- (void)showApp:(PTApp *)app in:(PTCatalog *)catalog;
@end

NS_ASSUME_NONNULL_END
