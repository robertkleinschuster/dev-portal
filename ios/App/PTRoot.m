#import "PTRoot.h"
#import "PTCatalogScreen.h"
#import "PTDevicesScreen.h"
#import "PTNotifications.h"
#import "PTTheme.h"

@implementation PTRoot {
    PTCatalogScreen *_catalog;
}

- (void)viewDidLoad {
    [super viewDidLoad];
    _catalog = [PTCatalogScreen new];
    UINavigationController *apps = [[UINavigationController alloc] initWithRootViewController:_catalog];
    apps.navigationBar.prefersLargeTitles = YES;
    apps.tabBarItem = [[UITabBarItem alloc] initWithTitle:@"Apps" image:[UIImage systemImageNamed:@"square.grid.2x2"]
                                            selectedImage:[UIImage systemImageNamed:@"square.grid.2x2.fill"]];
    UINavigationController *devices = [[UINavigationController alloc] initWithRootViewController:[PTDevicesScreen new]];
    devices.navigationBar.prefersLargeTitles = YES;
    devices.tabBarItem = [[UITabBarItem alloc] initWithTitle:@"Geräte" image:[UIImage systemImageNamed:@"ipad.and.iphone"] selectedImage:nil];
    self.viewControllers = @[apps, devices];
    self.view.tintColor = PTTheme.accent;
    [NSNotificationCenter.defaultCenter addObserver:self selector:@selector(openRequested:) name:PTOpenAppRequested object:nil];
}

- (void)openRequested:(NSNotification *)n {
    NSString *bundle = n.userInfo[@"bundle"];
    if (![bundle isKindOfClass:NSString.class]) return;
    [self dismissViewControllerAnimated:NO completion:nil];
    self.selectedIndex = 0;
    [_catalog openApp:bundle animated:YES];
}

- (void)applyLaunchArguments {
    NSUserDefaults *args = [[NSUserDefaults alloc] initWithSuiteName:nil];
    NSString *tab = [[args volatileDomainForName:NSArgumentDomain] objectForKey:@"PortalTab"];
    NSString *app = [[args volatileDomainForName:NSArgumentDomain] objectForKey:@"PortalApp"];
    [self loadViewIfNeeded];
    if ([tab isEqual:@"devices"]) self.selectedIndex = 1;
    if ([app isKindOfClass:NSString.class]) { self.selectedIndex = 0; [_catalog openApp:app animated:NO]; }
}

@end
