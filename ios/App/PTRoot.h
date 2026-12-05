// PTRoot - the two tabs: "Apps" (PTCatalogScreen) and "Geräte" (PTDevicesScreen), each in its own
// navigation. A tapped notification opens the app's page in "Apps".
//
// Launch arguments (tests, tools/ios shot; NSArgumentDomain only, nothing is kept):
//   -PortalTab apps|devices     the tab shown first
//   -PortalApp <bundle id>      an app's page
#import <UIKit/UIKit.h>

@interface PTRoot : UITabBarController
- (void)applyLaunchArguments;
@end
