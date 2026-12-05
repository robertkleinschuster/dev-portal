// PTActionButton - the capsule button beside an app (as the App Store's): "Installieren", "Aktualisieren",
// or a quiet "Aktuell" that still installs again when tapped (a reinstall is harmless and sometimes wanted).
#import <UIKit/UIKit.h>
#import "PTCatalog.h"

NS_ASSUME_NONNULL_BEGIN

@interface PTActionButton : UIButton
+ (instancetype)buttonLarge:(BOOL)large;
// the button for an app on this device: Unknown -> Installieren, Behind -> Aktualisieren, Current -> Aktuell
- (void)showState:(PTInstallState)state;
// an explicit title in the filled (prominent) style
- (void)showTitle:(NSString *)title prominent:(BOOL)prominent;
@end

NS_ASSUME_NONNULL_END
